-- =====================================================================
-- SIGO-Taller · Sistema Integral de Gestión de Taller Automotriz
-- Esquema transaccional PostgreSQL (v1.0)
-- =====================================================================
CREATE EXTENSION IF NOT EXISTS btree_gist;

-- ---------------------------------------------------------------------
-- Configuración global y seguridad
-- ---------------------------------------------------------------------
CREATE TABLE settings (
    key         TEXT PRIMARY KEY,
    value       TEXT NOT NULL,
    description TEXT
);

CREATE TABLE users (
    id              BIGSERIAL PRIMARY KEY,
    email           TEXT NOT NULL UNIQUE,
    password_hash   TEXT NOT NULL,
    full_name       TEXT NOT NULL,
    role            TEXT NOT NULL CHECK (role IN ('admin','recepcion','mecanico','bodeguero','auditor')),
    specialty       TEXT,
    license_number  TEXT,
    phone           TEXT,
    color           TEXT NOT NULL DEFAULT '#0d9488',
    mfa_secret      TEXT,
    mfa_enabled     BOOLEAN NOT NULL DEFAULT FALSE,
    active          BOOLEAN NOT NULL DEFAULT TRUE,
    last_login_at   TIMESTAMPTZ,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- Log de auditoría inmutable (RNF-06)
CREATE TABLE audit_log (
    id          BIGSERIAL PRIMARY KEY,
    occurred_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    user_id     BIGINT,
    user_email  TEXT,
    role        TEXT,
    action      TEXT NOT NULL,
    entity      TEXT NOT NULL,
    entity_id   TEXT,
    vehicle_id  BIGINT,
    ip          TEXT,
    user_agent  TEXT,
    method      TEXT,
    path        TEXT,
    status      INT,
    details     JSONB
);
CREATE INDEX idx_audit_time ON audit_log (occurred_at DESC);
CREATE INDEX idx_audit_vehicle ON audit_log (vehicle_id);

CREATE OR REPLACE FUNCTION fn_block_mutation() RETURNS trigger AS $$
BEGIN
    RAISE EXCEPTION 'IMMUTABLE: los registros de % no pueden modificarse ni eliminarse', TG_TABLE_NAME;
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER trg_audit_immutable BEFORE UPDATE OR DELETE ON audit_log
    FOR EACH ROW EXECUTE FUNCTION fn_block_mutation();

-- ---------------------------------------------------------------------
-- Catálogos del taller
-- ---------------------------------------------------------------------
CREATE TABLE branches (
    id      BIGSERIAL PRIMARY KEY,
    name    TEXT NOT NULL,
    address TEXT,
    phone   TEXT,
    active  BOOLEAN NOT NULL DEFAULT TRUE
);

CREATE TABLE bays (
    id        BIGSERIAL PRIMARY KEY,
    branch_id BIGINT NOT NULL REFERENCES branches(id),
    name      TEXT NOT NULL,
    bay_type  TEXT NOT NULL DEFAULT 'mecanica_general',
    active    BOOLEAN NOT NULL DEFAULT TRUE
);

CREATE TABLE insurers (
    id           BIGSERIAL PRIMARY KEY,
    name         TEXT NOT NULL,
    coverage_pct NUMERIC(5,2) NOT NULL DEFAULT 0 CHECK (coverage_pct BETWEEN 0 AND 100),
    phone        TEXT,
    active       BOOLEAN NOT NULL DEFAULT TRUE
);

CREATE TABLE service_catalog (
    id             BIGSERIAL PRIMARY KEY,
    code           TEXT NOT NULL UNIQUE,
    name           TEXT NOT NULL,
    category       TEXT NOT NULL,
    labor_price    NUMERIC(12,2) NOT NULL DEFAULT 0 CHECK (labor_price >= 0),
    parts_est_cost NUMERIC(12,2) NOT NULL DEFAULT 0 CHECK (parts_est_cost >= 0),
    duration_min   INT NOT NULL DEFAULT 60 CHECK (duration_min > 0),
    active         BOOLEAN NOT NULL DEFAULT TRUE
);

-- ---------------------------------------------------------------------
-- Clientes y Vehículos (RF-01, RF-02)
-- ---------------------------------------------------------------------
CREATE SEQUENCE customer_seq START 1001;

CREATE TABLE customers (
    id                BIGSERIAL PRIMARY KEY,
    customer_code     TEXT NOT NULL UNIQUE DEFAULT ('CLI-' || nextval('customer_seq')),
    full_name         TEXT NOT NULL,
    document_type     TEXT NOT NULL DEFAULT 'cedula',
    document_number   TEXT NOT NULL UNIQUE,
    email             TEXT,
    phone             TEXT,
    address           TEXT,
    city              TEXT,
    insurer_id        BIGINT REFERENCES insurers(id),
    policy_number     TEXT,
    preferred_channel TEXT NOT NULL DEFAULT 'whatsapp' CHECK (preferred_channel IN ('whatsapp','sms','email')),
    notes             TEXT,
    active            BOOLEAN NOT NULL DEFAULT TRUE,
    created_by        BIGINT REFERENCES users(id),
    created_at        TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at        TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX idx_customers_name ON customers (lower(full_name));

CREATE TABLE vehicles (
    id                 BIGSERIAL PRIMARY KEY,
    customer_id        BIGINT NOT NULL REFERENCES customers(id),
    plate              TEXT NOT NULL UNIQUE,
    vin                TEXT UNIQUE,
    brand              TEXT NOT NULL,
    model              TEXT NOT NULL,
    year               INT NOT NULL CHECK (year BETWEEN 1950 AND 2100),
    color              TEXT,
    engine_type        TEXT,
    fuel_type          TEXT NOT NULL DEFAULT 'gasolina' CHECK (fuel_type IN ('gasolina','diesel','hibrido','electrico','glp')),
    transmission       TEXT NOT NULL DEFAULT 'manual' CHECK (transmission IN ('manual','automatica','cvt')),
    current_mileage    INT NOT NULL DEFAULT 0 CHECK (current_mileage >= 0),
    brake_alert        BOOLEAN NOT NULL DEFAULT FALSE,
    oil_leak_alert     BOOLEAN NOT NULL DEFAULT FALSE,
    engine_light_alert BOOLEAN NOT NULL DEFAULT FALSE,
    warranty_active    BOOLEAN NOT NULL DEFAULT FALSE,
    critical_notes     TEXT,
    active             BOOLEAN NOT NULL DEFAULT TRUE,
    created_by         BIGINT REFERENCES users(id),
    created_at         TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at         TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX idx_vehicles_plate ON vehicles (upper(plate));
CREATE INDEX idx_vehicles_customer ON vehicles (customer_id);

CREATE TABLE vehicle_files (
    id           BIGSERIAL PRIMARY KEY,
    vehicle_id   BIGINT NOT NULL REFERENCES vehicles(id),
    order_id     BIGINT,
    category     TEXT NOT NULL CHECK (category IN ('ingreso','diagnostico','reparacion','entrega','documento','otro')),
    filename     TEXT NOT NULL,
    mime_type    TEXT NOT NULL,
    size_bytes   BIGINT NOT NULL,
    storage_path TEXT NOT NULL,
    description  TEXT,
    uploaded_by  BIGINT REFERENCES users(id),
    uploaded_at  TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- ---------------------------------------------------------------------
-- Órdenes de Servicio Técnico y Flujo de Trabajo (RF-03..RF-06, RN-03)
-- ---------------------------------------------------------------------
CREATE SEQUENCE order_seq START 1001;

CREATE TABLE service_orders (
    id              BIGSERIAL PRIMARY KEY,
    order_number    TEXT NOT NULL UNIQUE DEFAULT ('OT-' || nextval('order_seq')),
    vehicle_id      BIGINT NOT NULL REFERENCES vehicles(id),
    customer_id     BIGINT NOT NULL REFERENCES customers(id),
    mechanic_id     BIGINT NOT NULL REFERENCES users(id),
    bay_id          BIGINT NOT NULL REFERENCES bays(id),
    scheduled_start TIMESTAMPTZ NOT NULL,
    scheduled_end   TIMESTAMPTZ NOT NULL,
    status          TEXT NOT NULL DEFAULT 'ingresado'
                    CHECK (status IN (
                        'ingresado',
                        'en_diagnostico',
                        'presupuesto_enviado',
                        'aprobado',
                        'en_reparacion',
                        'control_calidad',
                        'listo_entrega',
                        'entregado',
                        'cancelado'
                    )),
    priority        TEXT NOT NULL DEFAULT 'normal' CHECK (priority IN ('normal','urgente','garantia')),
    entry_mileage   INT NOT NULL DEFAULT 0 CHECK (entry_mileage >= 0),
    exit_mileage    INT,
    fuel_level      TEXT NOT NULL DEFAULT '1/2',
    entry_reason    TEXT NOT NULL,
    entry_checklist JSONB NOT NULL DEFAULT '{}'::jsonb,
    notes           TEXT,
    cancel_reason   TEXT,
    warranty_days   INT NOT NULL DEFAULT 30,
    reminder_sent   BOOLEAN NOT NULL DEFAULT FALSE,
    delivered_at    TIMESTAMPTZ,
    created_by      BIGINT REFERENCES users(id),
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT chk_order_range CHECK (scheduled_end > scheduled_start),
    -- RN-03: una bahía física no puede tener dos órdenes activas solapadas
    CONSTRAINT excl_bay_overlap EXCLUDE USING gist (
        bay_id WITH =,
        tstzrange(scheduled_start, scheduled_end, '[)') WITH &&
    ) WHERE (status NOT IN ('entregado','cancelado'))
);
CREATE INDEX idx_orders_start ON service_orders (scheduled_start);
CREATE INDEX idx_orders_vehicle ON service_orders (vehicle_id);
CREATE INDEX idx_orders_status ON service_orders (status);

-- RN-01: una orden entregada es inmutable (no se borra ni se reabre su contenido)
CREATE OR REPLACE FUNCTION fn_protect_delivered_order() RETURNS trigger AS $$
BEGIN
    IF TG_OP = 'DELETE' THEN
        IF OLD.status = 'entregado' THEN
            RAISE EXCEPTION 'IMMUTABLE: una orden entregada no puede eliminarse';
        END IF;
        RETURN OLD;
    END IF;
    IF OLD.status = 'entregado' AND (NEW.status IS DISTINCT FROM OLD.status OR NEW.entry_reason IS DISTINCT FROM OLD.entry_reason) THEN
        RAISE EXCEPTION 'IMMUTABLE: una orden entregada no puede modificarse';
    END IF;
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER trg_protect_delivered_order BEFORE UPDATE OR DELETE ON service_orders
    FOR EACH ROW EXECUTE FUNCTION fn_protect_delivered_order();

CREATE TABLE order_status_log (
    id          BIGSERIAL PRIMARY KEY,
    order_id    BIGINT NOT NULL REFERENCES service_orders(id),
    from_status TEXT,
    to_status   TEXT NOT NULL,
    note        TEXT,
    changed_by  BIGINT REFERENCES users(id),
    changed_at  TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX idx_order_log_order ON order_status_log (order_id);

CREATE TABLE inspection_checklists (
    id                BIGSERIAL PRIMARY KEY,
    order_id          BIGINT NOT NULL REFERENCES service_orders(id),
    inspector_id      BIGINT NOT NULL REFERENCES users(id),
    items             JSONB NOT NULL DEFAULT '{}'::jsonb,
    overall_condition TEXT NOT NULL DEFAULT 'regular' CHECK (overall_condition IN ('bueno','regular','critico')),
    summary           TEXT,
    created_at        TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE technical_notes (
    id              BIGSERIAL PRIMARY KEY,
    order_id        BIGINT NOT NULL REFERENCES service_orders(id),
    author_id       BIGINT NOT NULL REFERENCES users(id),
    findings        TEXT NOT NULL,
    root_cause      TEXT,
    work_performed  TEXT,
    recommendations TEXT,
    signed          BOOLEAN NOT NULL DEFAULT FALSE,
    signed_at       TIMESTAMPTZ,
    signature_hash  TEXT,
    parent_note_id  BIGINT REFERENCES technical_notes(id),
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE OR REPLACE FUNCTION fn_protect_signed_notes() RETURNS trigger AS $$
BEGIN
    IF TG_OP = 'DELETE' AND OLD.signed THEN
        RAISE EXCEPTION 'IMMUTABLE: una nota técnica firmada no puede eliminarse';
    END IF;
    IF TG_OP = 'UPDATE' AND OLD.signed THEN
        RAISE EXCEPTION 'IMMUTABLE: una nota técnica firmada no puede modificarse; registre una adenda';
    END IF;
    RETURN COALESCE(NEW, OLD);
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER trg_protect_signed_notes BEFORE UPDATE OR DELETE ON technical_notes
    FOR EACH ROW EXECUTE FUNCTION fn_protect_signed_notes();

-- Notificaciones multicanal (RF-11)
CREATE TABLE notifications (
    id           BIGSERIAL PRIMARY KEY,
    customer_id  BIGINT NOT NULL REFERENCES customers(id),
    order_id     BIGINT REFERENCES service_orders(id),
    channel      TEXT NOT NULL CHECK (channel IN ('whatsapp','sms','email')),
    kind         TEXT NOT NULL,
    recipient    TEXT NOT NULL,
    message      TEXT NOT NULL,
    status       TEXT NOT NULL DEFAULT 'enviado',
    provider     TEXT,
    provider_ref TEXT,
    created_at   TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- ---------------------------------------------------------------------
-- Presupuestos / Cotizaciones y Aprobación (RF-07, RF-08)
-- ---------------------------------------------------------------------
CREATE TABLE quotes (
    id              BIGSERIAL PRIMARY KEY,
    order_id        BIGINT NOT NULL REFERENCES service_orders(id),
    title           TEXT NOT NULL,
    status          TEXT NOT NULL DEFAULT 'borrador'
                    CHECK (status IN ('borrador','enviado','parcial','aprobado','rechazado')),
    discount_pct    NUMERIC(5,2) NOT NULL DEFAULT 0 CHECK (discount_pct BETWEEN 0 AND 100),
    notes           TEXT,
    otp_code        TEXT,
    otp_expires_at  TIMESTAMPTZ,
    approval_method TEXT,
    signed_by_name  TEXT,
    approved_at     TIMESTAMPTZ,
    created_by      BIGINT REFERENCES users(id),
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- ---------------------------------------------------------------------
-- Inventario de Repuestos y Kardex por Sucursal (RF-14)
-- ---------------------------------------------------------------------
CREATE TABLE parts (
    id         BIGSERIAL PRIMARY KEY,
    sku        TEXT NOT NULL UNIQUE,
    name       TEXT NOT NULL,
    category   TEXT NOT NULL,
    brand      TEXT,
    unit       TEXT NOT NULL DEFAULT 'unidad',
    cost_price NUMERIC(12,2) NOT NULL DEFAULT 0 CHECK (cost_price >= 0),
    sale_price NUMERIC(12,2) NOT NULL DEFAULT 0 CHECK (sale_price >= 0),
    min_stock  NUMERIC(12,2) NOT NULL DEFAULT 2 CHECK (min_stock >= 0),
    active     BOOLEAN NOT NULL DEFAULT TRUE
);

CREATE TABLE branch_stock (
    part_id   BIGINT NOT NULL REFERENCES parts(id),
    branch_id BIGINT NOT NULL REFERENCES branches(id),
    quantity  NUMERIC(12,2) NOT NULL DEFAULT 0 CHECK (quantity >= 0),
    PRIMARY KEY (part_id, branch_id)
);

CREATE TABLE service_part_kits (
    service_id BIGINT NOT NULL REFERENCES service_catalog(id),
    part_id    BIGINT NOT NULL REFERENCES parts(id),
    qty        NUMERIC(12,2) NOT NULL DEFAULT 1 CHECK (qty > 0),
    PRIMARY KEY (service_id, part_id)
);

CREATE TABLE quote_items (
    id           BIGSERIAL PRIMARY KEY,
    quote_id     BIGINT NOT NULL REFERENCES quotes(id) ON DELETE CASCADE,
    service_id   BIGINT REFERENCES service_catalog(id),
    part_id      BIGINT REFERENCES parts(id),
    item_type    TEXT NOT NULL DEFAULT 'mano_obra' CHECK (item_type IN ('mano_obra','repuesto','tercero')),
    description  TEXT NOT NULL,
    qty          NUMERIC(12,2) NOT NULL DEFAULT 1 CHECK (qty > 0),
    unit_price   NUMERIC(12,2) NOT NULL DEFAULT 0 CHECK (unit_price >= 0),
    part_cost    NUMERIC(12,2) NOT NULL DEFAULT 0 CHECK (part_cost >= 0),
    discount_pct NUMERIC(5,2) NOT NULL DEFAULT 0 CHECK (discount_pct BETWEEN 0 AND 100),
    status       TEXT NOT NULL DEFAULT 'propuesto'
                 CHECK (status IN ('propuesto','aprobado','rechazado','en_proceso','completado')),
    completed_by BIGINT REFERENCES users(id),
    completed_at TIMESTAMPTZ
);

CREATE OR REPLACE FUNCTION fn_protect_completed_quote_item() RETURNS trigger AS $$
BEGIN
    IF OLD.status = 'completado' THEN
        RAISE EXCEPTION 'IMMUTABLE: un ítem completado en una orden no puede eliminarse ni modificarse';
    END IF;
    RETURN COALESCE(NEW, OLD);
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER trg_protect_completed_quote_item BEFORE UPDATE OR DELETE ON quote_items
    FOR EACH ROW EXECUTE FUNCTION fn_protect_completed_quote_item();

CREATE TABLE stock_movements (
    id            BIGSERIAL PRIMARY KEY,
    part_id       BIGINT NOT NULL REFERENCES parts(id),
    branch_id     BIGINT NOT NULL REFERENCES branches(id),
    order_id      BIGINT REFERENCES service_orders(id),
    quote_item_id BIGINT REFERENCES quote_items(id),
    movement_type TEXT NOT NULL CHECK (movement_type IN ('entrada','salida','ajuste','traslado_out','traslado_in','devolucion')),
    qty           NUMERIC(12,2) NOT NULL,
    stock_after   NUMERIC(12,2) NOT NULL,
    notes         TEXT,
    created_by    BIGINT REFERENCES users(id),
    created_at    TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX idx_stock_mov_part ON stock_movements (part_id, created_at DESC);

-- ---------------------------------------------------------------------
-- Facturación, Caja Ciega y Comisiones (RF-12, RF-13, RN-02)
-- ---------------------------------------------------------------------
CREATE TABLE cash_sessions (
    id              BIGSERIAL PRIMARY KEY,
    user_id         BIGINT NOT NULL REFERENCES users(id),
    branch_id       BIGINT NOT NULL REFERENCES branches(id),
    opened_at       TIMESTAMPTZ NOT NULL DEFAULT now(),
    closed_at       TIMESTAMPTZ,
    opening_amount  NUMERIC(12,2) NOT NULL DEFAULT 0 CHECK (opening_amount >= 0),
    counted_amount  NUMERIC(12,2),
    expected_amount NUMERIC(12,2),
    difference      NUMERIC(12,2),
    status          TEXT NOT NULL DEFAULT 'abierta' CHECK (status IN ('abierta','cerrada')),
    notes           TEXT
);
CREATE UNIQUE INDEX uq_cash_open ON cash_sessions (user_id) WHERE status = 'abierta';

CREATE SEQUENCE invoice_seq START 1;

CREATE TABLE invoices (
    id              BIGSERIAL PRIMARY KEY,
    invoice_number  TEXT NOT NULL UNIQUE,
    access_key      TEXT NOT NULL UNIQUE,
    customer_id     BIGINT NOT NULL REFERENCES customers(id),
    order_id        BIGINT REFERENCES service_orders(id),
    branch_id       BIGINT NOT NULL REFERENCES branches(id),
    cash_session_id BIGINT REFERENCES cash_sessions(id),
    subtotal        NUMERIC(12,2) NOT NULL DEFAULT 0,
    discount_total  NUMERIC(12,2) NOT NULL DEFAULT 0,
    tax_rate        NUMERIC(5,2) NOT NULL DEFAULT 15,
    tax_total       NUMERIC(12,2) NOT NULL DEFAULT 0,
    total           NUMERIC(12,2) NOT NULL DEFAULT 0,
    paid_total      NUMERIC(12,2) NOT NULL DEFAULT 0,
    status          TEXT NOT NULL DEFAULT 'emitida' CHECK (status IN ('emitida','parcial','pagada','anulada')),
    issued_by       BIGINT REFERENCES users(id),
    issued_at       TIMESTAMPTZ NOT NULL DEFAULT now(),
    void_reason     TEXT,
    voided_at       TIMESTAMPTZ
);

CREATE TABLE invoice_items (
    id              BIGSERIAL PRIMARY KEY,
    invoice_id      BIGINT NOT NULL REFERENCES invoices(id) ON DELETE CASCADE,
    quote_item_id   BIGINT REFERENCES quote_items(id),
    description     TEXT NOT NULL,
    qty             NUMERIC(12,2) NOT NULL DEFAULT 1,
    unit_price      NUMERIC(12,2) NOT NULL DEFAULT 0,
    discount_amount NUMERIC(12,2) NOT NULL DEFAULT 0,
    total           NUMERIC(12,2) NOT NULL DEFAULT 0
);

CREATE TABLE payments (
    id              BIGSERIAL PRIMARY KEY,
    invoice_id      BIGINT NOT NULL REFERENCES invoices(id),
    cash_session_id BIGINT REFERENCES cash_sessions(id),
    method          TEXT NOT NULL CHECK (method IN ('efectivo','tarjeta','transferencia','cheque')),
    amount          NUMERIC(12,2) NOT NULL CHECK (amount > 0),
    reference       TEXT,
    received_by     BIGINT REFERENCES users(id),
    paid_at         TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE commission_rules (
    id          BIGSERIAL PRIMARY KEY,
    mechanic_id BIGINT NOT NULL REFERENCES users(id),
    service_id  BIGINT REFERENCES service_catalog(id),
    rule_type   TEXT NOT NULL CHECK (rule_type IN ('porcentaje','fijo','porcentaje_neto')),
    value       NUMERIC(12,2) NOT NULL CHECK (value >= 0),
    active      BOOLEAN NOT NULL DEFAULT TRUE
);

CREATE TABLE commission_settlements (
    id               BIGSERIAL PRIMARY KEY,
    mechanic_id      BIGINT NOT NULL REFERENCES users(id),
    period_start     DATE NOT NULL,
    period_end       DATE NOT NULL,
    gross_total      NUMERIC(12,2) NOT NULL DEFAULT 0,
    commission_total NUMERIC(12,2) NOT NULL DEFAULT 0,
    items_count      INT NOT NULL DEFAULT 0,
    created_by       BIGINT REFERENCES users(id),
    created_at       TIMESTAMPTZ NOT NULL DEFAULT now()
);
