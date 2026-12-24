-- Multi-tenant: una base compartida, filas aisladas por empresa (RLS).
-- La API entra como superusuario y hace SET ROLE sigo_app por petición;
-- sigo_app no tiene BYPASSRLS, así que solo ve su tenant_id.

CREATE OR REPLACE FUNCTION fn_current_tenant() RETURNS bigint
LANGUAGE sql STABLE AS $$
    SELECT NULLIF(current_setting('app.tenant_id', true), '')::bigint
$$;

CREATE TABLE IF NOT EXISTS tenants (
    id          BIGSERIAL PRIMARY KEY,
    slug        TEXT NOT NULL UNIQUE,
    name        TEXT NOT NULL,
    legal_name  TEXT,
    tax_id      TEXT,
    active      BOOLEAN NOT NULL DEFAULT TRUE,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now()
);

INSERT INTO tenants (slug, name, legal_name, tax_id)
VALUES
    ('autotech', 'AutoTech SIGO', 'AutoTech SIGO Taller Automotriz', '1790012345001'),
    ('pacifico', 'Taller Pacífico', 'Taller Pacífico Cía. Ltda.', '0991234567001')
ON CONFLICT (slug) DO UPDATE
SET name = EXCLUDED.name, legal_name = EXCLUDED.legal_name, tax_id = EXCLUDED.tax_id;

ALTER TABLE settings ADD COLUMN IF NOT EXISTS tenant_id BIGINT;

UPDATE settings
   SET tenant_id = (SELECT id FROM tenants WHERE slug = 'autotech')
 WHERE tenant_id IS NULL;

DO $$
BEGIN
    IF EXISTS (
        SELECT 1
          FROM pg_index i
          JOIN pg_attribute a ON a.attrelid = i.indrelid AND a.attnum = ANY (i.indkey)
         WHERE i.indrelid = 'settings'::regclass
           AND i.indisprimary
           AND a.attname = 'key'
           AND NOT EXISTS (
               SELECT 1 FROM pg_attribute a2
                WHERE a2.attrelid = i.indrelid
                  AND a2.attnum = ANY (i.indkey)
                  AND a2.attname = 'tenant_id'
           )
    ) THEN
        ALTER TABLE settings DROP CONSTRAINT settings_pkey;
        ALTER TABLE settings ALTER COLUMN tenant_id SET NOT NULL;
        ALTER TABLE settings ADD PRIMARY KEY (tenant_id, key);
    END IF;
END $$;

ALTER TABLE settings ALTER COLUMN tenant_id SET DEFAULT fn_current_tenant();
ALTER TABLE settings DROP CONSTRAINT IF EXISTS settings_tenant_fk;
ALTER TABLE settings ADD CONSTRAINT settings_tenant_fk FOREIGN KEY (tenant_id) REFERENCES tenants(id);

INSERT INTO settings (tenant_id, key, value, description)
SELECT p.id, s.key, s.value, s.description
  FROM settings s
  JOIN tenants a ON a.id = s.tenant_id AND a.slug = 'autotech'
  JOIN tenants p ON p.slug = 'pacifico'
ON CONFLICT (tenant_id, key) DO NOTHING;

UPDATE settings SET value = 'Taller Pacífico'
 WHERE key = 'taller_nombre' AND tenant_id = (SELECT id FROM tenants WHERE slug = 'pacifico');
UPDATE settings SET value = '0991234567001'
 WHERE key = 'taller_ruc' AND tenant_id = (SELECT id FROM tenants WHERE slug = 'pacifico');

DO $stamp$
DECLARE
    t text;
    v_tenant bigint;
BEGIN
    SELECT id INTO v_tenant FROM tenants WHERE slug = 'autotech';
    FOREACH t IN ARRAY ARRAY[
        'users','branches','bays','insurers','service_catalog','customers','vehicles','vehicle_files',
        'service_orders','order_status_log','inspection_checklists','technical_notes','notifications','quotes',
        'parts','branch_stock','service_part_kits','quote_items','stock_movements','cash_sessions','invoices',
        'invoice_items','payments','commission_rules','commission_settlements'
    ]
    LOOP
        EXECUTE format('ALTER TABLE %I ADD COLUMN IF NOT EXISTS tenant_id bigint', t);
        EXECUTE format('UPDATE %I SET tenant_id = $1 WHERE tenant_id IS NULL', t) USING v_tenant;
        EXECUTE format('ALTER TABLE %I ALTER COLUMN tenant_id SET NOT NULL', t);
        EXECUTE format('ALTER TABLE %I ALTER COLUMN tenant_id SET DEFAULT fn_current_tenant()', t);
        EXECUTE format('CREATE INDEX IF NOT EXISTS %I ON %I (tenant_id)', 'idx_' || t || '_tenant', t);
        EXECUTE format('ALTER TABLE %I DROP CONSTRAINT IF EXISTS %I', t, t || '_tenant_fk');
        EXECUTE format('ALTER TABLE %I ADD CONSTRAINT %I FOREIGN KEY (tenant_id) REFERENCES tenants(id)', t, t || '_tenant_fk');
    END LOOP;
END
$stamp$;

ALTER TABLE audit_log ADD COLUMN IF NOT EXISTS tenant_id BIGINT;
ALTER TABLE audit_log ALTER COLUMN tenant_id SET DEFAULT fn_current_tenant();
CREATE INDEX IF NOT EXISTS idx_audit_tenant ON audit_log (tenant_id, occurred_at DESC);
ALTER TABLE audit_log DROP CONSTRAINT IF EXISTS audit_log_tenant_fk;
ALTER TABLE audit_log ADD CONSTRAINT audit_log_tenant_fk FOREIGN KEY (tenant_id) REFERENCES tenants(id);

ALTER TABLE users DROP CONSTRAINT IF EXISTS users_email_key;
CREATE UNIQUE INDEX IF NOT EXISTS uq_users_tenant_email ON users (tenant_id, lower(email));

ALTER TABLE customers DROP CONSTRAINT IF EXISTS customers_document_number_key;
CREATE UNIQUE INDEX IF NOT EXISTS uq_customers_tenant_document ON customers (tenant_id, document_number);

ALTER TABLE vehicles DROP CONSTRAINT IF EXISTS vehicles_plate_key;
CREATE UNIQUE INDEX IF NOT EXISTS uq_vehicles_tenant_plate ON vehicles (tenant_id, upper(plate));

ALTER TABLE vehicles DROP CONSTRAINT IF EXISTS vehicles_vin_key;
CREATE UNIQUE INDEX IF NOT EXISTS uq_vehicles_tenant_vin ON vehicles (tenant_id, vin) WHERE vin IS NOT NULL;

ALTER TABLE service_catalog DROP CONSTRAINT IF EXISTS service_catalog_code_key;
CREATE UNIQUE INDEX IF NOT EXISTS uq_catalog_tenant_code ON service_catalog (tenant_id, code);

ALTER TABLE parts DROP CONSTRAINT IF EXISTS parts_sku_key;
CREATE UNIQUE INDEX IF NOT EXISTS uq_parts_tenant_sku ON parts (tenant_id, sku);

DO $$
BEGIN
    IF NOT EXISTS (SELECT 1 FROM pg_roles WHERE rolname = 'sigo_app') THEN
        CREATE ROLE sigo_app NOLOGIN NOSUPERUSER NOBYPASSRLS;
    END IF;
END $$;

GRANT USAGE ON SCHEMA public TO sigo_app;
GRANT SELECT, INSERT, UPDATE, DELETE ON ALL TABLES IN SCHEMA public TO sigo_app;
GRANT USAGE, SELECT, UPDATE ON ALL SEQUENCES IN SCHEMA public TO sigo_app;
REVOKE ALL ON tenants FROM sigo_app;
GRANT SELECT ON tenants TO sigo_app;

DO $rls$
DECLARE
    t text;
BEGIN
    FOREACH t IN ARRAY ARRAY[
        'settings','users','audit_log','branches','bays','insurers','service_catalog','customers','vehicles','vehicle_files',
        'service_orders','order_status_log','inspection_checklists','technical_notes','notifications','quotes',
        'parts','branch_stock','service_part_kits','quote_items','stock_movements','cash_sessions','invoices',
        'invoice_items','payments','commission_rules','commission_settlements'
    ]
    LOOP
        EXECUTE format('ALTER TABLE %I ENABLE ROW LEVEL SECURITY', t);
        EXECUTE format('ALTER TABLE %I FORCE ROW LEVEL SECURITY', t);
        EXECUTE format('DROP POLICY IF EXISTS tenant_isolation ON %I', t);
        EXECUTE format(
            'CREATE POLICY tenant_isolation ON %I USING (tenant_id = fn_current_tenant()) WITH CHECK (tenant_id = fn_current_tenant())',
            t);
    END LOOP;
END
$rls$;

DO $pacifico$
DECLARE
    v_tenant bigint;
    v_branch bigint;
    v_bay bigint;
    v_customer bigint;
    v_vehicle bigint;
    v_mechanic bigint;
    v_recepcion bigint;
    v_part bigint;
BEGIN
    SELECT id INTO v_tenant FROM tenants WHERE slug = 'pacifico';
    IF EXISTS (SELECT 1 FROM users WHERE email = 'admin@tallerpacifico.com') THEN
        RETURN;
    END IF;

    INSERT INTO users (email, password_hash, full_name, role, specialty, color, tenant_id)
    SELECT 'admin@tallerpacifico.com', password_hash, 'Ing. Paula Cedeño', 'admin', 'Dirección de Operaciones', '#0f172a', v_tenant
      FROM users WHERE email = 'admin@sigotaller.com';

    INSERT INTO users (email, password_hash, full_name, role, specialty, color, tenant_id)
    SELECT 'recepcion@tallerpacifico.com', password_hash, 'Marcos Vera', 'recepcion', 'Asesoría de Servicio', '#7c3aed', v_tenant
      FROM users WHERE email = 'recepcion@sigotaller.com';

    INSERT INTO users (email, password_hash, full_name, role, specialty, license_number, color, tenant_id)
    SELECT 'mecanico@tallerpacifico.com', password_hash, 'Luis Zambrano', 'mecanico', 'Mantenimiento de flota', 'MEC-GYE-4410', '#0d9488', v_tenant
      FROM users WHERE email = 'mecanico.torres@sigotaller.com';

    SELECT id INTO v_recepcion FROM users WHERE email = 'recepcion@tallerpacifico.com';
    SELECT id INTO v_mechanic FROM users WHERE email = 'mecanico@tallerpacifico.com';

    INSERT INTO branches (name, address, phone, tenant_id)
    VALUES ('Matriz Guayaquil', 'Av. Francisco de Orellana y Nahim Isaías', '04-230-1100', v_tenant)
    RETURNING id INTO v_branch;

    INSERT INTO bays (branch_id, name, bay_type, tenant_id)
    VALUES (v_branch, 'Bahía Pacífico 1', 'mecanica_general', v_tenant)
    RETURNING id INTO v_bay;

    INSERT INTO customers (full_name, document_type, document_number, email, phone, city, preferred_channel, created_by, tenant_id)
    VALUES ('Distribuidora Costa Azul', 'ruc', '0998887776001', 'flota@costazul.com', '+593991110022', 'Guayaquil', 'email', v_recepcion, v_tenant)
    RETURNING id INTO v_customer;

    INSERT INTO vehicles (customer_id, plate, vin, brand, model, year, color, fuel_type, transmission, current_mileage, created_by, tenant_id)
    VALUES (v_customer, 'GYE-2201', '8AJPA3CD5P6543210', 'Chevrolet', 'D-Max', 2024, 'Azul', 'diesel', 'manual', 18200, v_recepcion, v_tenant)
    RETURNING id INTO v_vehicle;

    INSERT INTO service_orders (
        vehicle_id, customer_id, mechanic_id, bay_id, scheduled_start, scheduled_end,
        status, entry_mileage, entry_reason, created_by, tenant_id)
    VALUES (
        v_vehicle, v_customer, v_mechanic, v_bay, now(), now() + interval '3 hours',
        'ingresado', 18200, 'Mantenimiento de flota 15.000 km', v_recepcion, v_tenant);

    INSERT INTO parts (sku, name, category, brand, unit, cost_price, sale_price, min_stock, tenant_id)
    VALUES ('PAC-ACE-15W40', 'Aceite Diésel 15W-40 (Galón)', 'Lubricantes', 'Shell', 'galon', 26.00, 39.00, 4, v_tenant)
    RETURNING id INTO v_part;

    INSERT INTO branch_stock (part_id, branch_id, quantity, tenant_id)
    VALUES (v_part, v_branch, 20, v_tenant);
END
$pacifico$;

SELECT setval('users_id_seq', GREATEST((SELECT MAX(id) FROM users), 1));

-- Integridad entre empresas. RLS no se aplica al validar llaves foráneas,
-- así que cada referencia debe exigir también el mismo tenant_id.
DO $fk$
DECLARE r record;
BEGIN
    FOR r IN
        SELECT c.conrelid::regclass AS hijo, c.confrelid::regclass AS padre,
               a.attname AS col, left(c.conname, 55) || '_tn' AS nombre
          FROM pg_constraint c
          JOIN pg_attribute a  ON a.attrelid = c.conrelid  AND a.attnum = c.conkey[1]
          JOIN pg_attribute fa ON fa.attrelid = c.confrelid AND fa.attnum = c.confkey[1]
         WHERE c.contype = 'f' AND array_length(c.conkey, 1) = 1
           AND c.connamespace = 'public'::regnamespace
           AND fa.attname = 'id' AND c.confrelid <> 'tenants'::regclass
           AND c.conrelid <> 'audit_log'::regclass
           AND EXISTS (SELECT 1 FROM pg_attribute t WHERE t.attrelid = c.conrelid  AND t.attname = 'tenant_id')
           AND EXISTS (SELECT 1 FROM pg_attribute t WHERE t.attrelid = c.confrelid AND t.attname = 'tenant_id')
    LOOP
        EXECUTE format('CREATE UNIQUE INDEX IF NOT EXISTS %I ON %s (id, tenant_id)',
                       'uq_' || r.padre::text || '_id_tenant', r.padre);
        IF NOT EXISTS (SELECT 1 FROM pg_constraint WHERE conname = r.nombre AND conrelid = r.hijo) THEN
            EXECUTE format('ALTER TABLE %s ADD CONSTRAINT %I FOREIGN KEY (%I, tenant_id) REFERENCES %s (id, tenant_id)',
                           r.hijo, r.nombre, r.col, r.padre);
        END IF;
    END LOOP;
END
$fk$;
