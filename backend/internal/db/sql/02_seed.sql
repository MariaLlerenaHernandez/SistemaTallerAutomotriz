-- =====================================================================
-- SIGO-Taller · Datos iniciales de demostración
-- =====================================================================

INSERT INTO settings (key, value, description) VALUES
('taller_nombre', 'AutoTech SIGO Taller Automotriz', 'Nombre comercial del taller'),
('taller_ruc', '1790012345001', 'RUC / Identificación tributaria'),
('taller_iva', '15', 'Porcentaje de IVA vigente'),
('descuento_max_sin_admin', '10', 'Descuento máximo (%) sin autorización de admin'),
('mfa_obligatorio', 'false', 'Exigir MFA TOTP para operaciones sensibles/financieras'),
('recordatorios_activos', 'true', 'Enviar notificaciones automáticas de seguimiento'),
('nota_bloqueo_horas', '24', 'Horas tras las cuales una nota técnica queda bloqueada');

INSERT INTO branches (id, name, address, phone) VALUES
(1, 'Matriz Norte', 'Av. Eloy Alfaro N45-120 y Los Pinos', '02-245-8900'),
(2, 'Sucursal Sur', 'Av. Maldonado S12-45 y Quimiag', '02-265-3310');
SELECT setval('branches_id_seq', 2);

INSERT INTO bays (id, branch_id, name, bay_type) VALUES
(1, 1, 'Bahía 1 · Elevador Hidráulico', 'mecanica_general'),
(2, 1, 'Bahía 2 · Alineación y Frenos', 'frenos_suspension'),
(3, 1, 'Bahía 3 · Diagnóstico Electrónico', 'diagnostico'),
(4, 2, 'Bahía Sur 1 · Mantenimiento Express', 'express');
SELECT setval('bays_id_seq', 4);

INSERT INTO insurers (id, name, coverage_pct, phone) VALUES
(1, 'Particular / Sin Convenio', 0, ''),
(2, 'Seguros Equinoccial', 80, '1800-378-466'),
(3, 'Flota Corporativa Andes', 90, '02-398-1100');
SELECT setval('insurers_id_seq', 3);

INSERT INTO service_catalog (id, code, name, category, labor_price, parts_est_cost, duration_min) VALUES
(1, 'MNT-001', 'Mantenimiento Preventivo 10.000 km', 'Mantenimiento', 45.00, 38.00, 60),
(2, 'FRN-002', 'Cambio de Pastillas y Rectificación de Discos', 'Frenos', 55.00, 65.00, 90),
(3, 'DGN-003', 'Diagnóstico Computarizado OBD-II + Osciloscopio', 'Diagnóstico', 35.00, 0.00, 45),
(4, 'SUS-004', 'Alineación 3D, Balanceo y Revisión de Suspensión', 'Suspensión', 40.00, 15.00, 60),
(5, 'MTR-005', 'Cambio de Kit de Distribución y Bomba de Agua', 'Motor', 160.00, 145.00, 240),
(6, 'ELC-006', 'Revisión Sistema de Carga y Arranque', 'Electricidad', 35.00, 25.00, 60);
SELECT setval('service_catalog_id_seq', 6);

INSERT INTO parts (id, sku, name, category, brand, unit, cost_price, sale_price, min_stock) VALUES
(1, 'REP-ACE-5W30', 'Aceite Sintético 5W-30 (Galón 4L)', 'Lubricantes', 'Mobil 1', 'galon', 28.00, 42.00, 5),
(2, 'REP-FIL-ACE', 'Filtro de Aceite Universal OEM', 'Filtros', 'Bosch', 'unidad', 6.50, 12.00, 10),
(3, 'REP-PAS-DEL', 'Juego Pastillas de Freno Cerámicas Delanteras', 'Frenos', 'Brembo', 'juego', 38.00, 68.00, 4),
(4, 'REP-LIQ-DOT4', 'Líquido de Frenos DOT 4 (500 ml)', 'Frenos', 'ATE', 'frasco', 5.00, 10.00, 6),
(5, 'REP-BUJ-IRD', 'Bujía Iridium IX', 'Encendido', 'NGK', 'unidad', 8.00, 15.00, 12),
(6, 'REP-KIT-DIS', 'Kit Banda de Distribución + Tensor', 'Motor', 'Gates', 'kit', 95.00, 155.00, 2);
SELECT setval('parts_id_seq', 6);

INSERT INTO branch_stock (part_id, branch_id, quantity) VALUES
(1, 1, 18), (2, 1, 25), (3, 1, 10), (4, 1, 14), (5, 1, 30), (6, 1, 4),
(1, 2, 8),  (2, 2, 12), (3, 2, 5),  (4, 2, 6),  (5, 2, 16), (6, 2, 2);

INSERT INTO service_part_kits (service_id, part_id, qty) VALUES
(1, 1, 1),
(1, 2, 1),
(2, 3, 1),
(2, 4, 1);

INSERT INTO customers (id, full_name, document_type, document_number, email, phone, address, city, insurer_id, preferred_channel, created_by) VALUES
(1, 'Mateo Villacís Paredes', 'cedula', '1718456210', 'mateo.villacis@ejemplo.com', '+593991234567', 'Av. Amazonas N34-110', 'Quito', 1, 'whatsapp', 2),
(2, 'Valeria Mendoza Ríos', 'cedula', '1720998811', 'valeria.mendoza@ejemplo.com', '+593987654321', 'Calle La Niña E4-22', 'Quito', 2, 'email', 2),
(3, 'Logística Andina S.A.', 'ruc', '1792345678001', 'flota@logisticaandina.com', '+593995551234', 'Parque Industrial Norte', 'Quito', 3, 'email', 2);
SELECT setval('customer_seq', 1003);
SELECT setval('customers_id_seq', 3);

INSERT INTO vehicles (id, customer_id, plate, vin, brand, model, year, color, engine_type, fuel_type, transmission, current_mileage, brake_alert, oil_leak_alert, engine_light_alert, critical_notes, created_by) VALUES
(1, 1, 'PBA-4821', '1HGBH41JXMN109186', 'Toyota', 'Corolla Cross', 2022, 'Gris Plata', '2.0L Dynamic Force', 'gasolina', 'cvt', 42500, TRUE, FALSE, FALSE, 'Pastillas delanteras al 20% en última revisión', 2),
(2, 2, 'PBX-9104', '3N1AB7AP8HY221045', 'Mazda', 'CX-5', 2021, 'Rojo Cristal', '2.5L Skyactiv-G', 'gasolina', 'automatica', 58300, FALSE, TRUE, TRUE, 'Check engine P0420 intermitente y ligera sudoración en empaque de tapa válvulas', 2),
(3, 3, 'PCQ-3310', '8AJDB3CD0K1234567', 'Toyota', 'Hilux 4x4', 2023, 'Blanco', '2.8L Turbo Diésel', 'diesel', 'manual', 71200, FALSE, FALSE, FALSE, 'Vehículo de flota corporativa con mantenimiento cada 10.000 km', 2);
SELECT setval('vehicles_id_seq', 3);

-- Órdenes de servicio en distintas etapas del flujo de trabajo
INSERT INTO service_orders (id, order_number, vehicle_id, customer_id, mechanic_id, bay_id, scheduled_start, scheduled_end, status, priority, entry_mileage, fuel_level, entry_reason, entry_checklist, created_by) VALUES
(1, 'OT-1001', 1, 1, 3, 2, now() - interval '2 hours', now() + interval '1 hour', 'en_reparacion', 'urgente', 42500, '3/4',
 'Chillido metálico al frenar y mantenimiento de 40.000 km',
 '{"luces":"ok","llantas":"ok","carroceria":"sin_golpes","herramienta_auxiliar":true}'::jsonb, 2),
(2, 'OT-1002', 2, 2, 4, 3, now() + interval '1 hour', now() + interval '3 hours', 'en_diagnostico', 'normal', 58300, '1/2',
 'Luz Check Engine encendida y olor a aceite quemado',
 '{"luces":"ok","llantas":"desgaste_medio","carroceria":"rayon_parachoque_trasero","herramienta_auxiliar":true}'::jsonb, 2),
(3, 'OT-1003', 3, 3, 3, 1, now() - interval '2 days', now() - interval '1 day', 'entregado', 'normal', 70100, 'full',
 'Mantenimiento preventivo 70.000 km',
 '{"luces":"ok","llantas":"ok","carroceria":"ok","herramienta_auxiliar":true}'::jsonb, 2);
SELECT setval('order_seq', 1003);
SELECT setval('service_orders_id_seq', 3);

INSERT INTO order_status_log (order_id, from_status, to_status, note, changed_by) VALUES
(1, NULL, 'ingresado', 'Recepción en Matriz Norte', 2),
(1, 'ingresado', 'en_diagnostico', 'Asignado a Bahía 2', 2),
(1, 'en_diagnostico', 'presupuesto_enviado', 'Cotización enviada por WhatsApp', 3),
(1, 'presupuesto_enviado', 'aprobado', 'Cliente aprobó cambio de pastillas y mantenimiento', 2),
(1, 'aprobado', 'en_reparacion', 'Inicio de trabajo mecánico', 3),
(2, NULL, 'ingresado', 'Ingreso para escaneo OBD-II', 2),
(2, 'ingresado', 'en_diagnostico', 'En revisión electrónica', 4),
(3, NULL, 'ingresado', 'Ingreso de flota', 2),
(3, 'ingresado', 'entregado', 'Mantenimiento completado y entregado', 2);

INSERT INTO quotes (id, order_id, title, status, discount_pct, notes, approval_method, signed_by_name, approved_at, created_by) VALUES
(1, 1, 'Presupuesto OT-1001 · Frenos y Mantenimiento 40k', 'aprobado', 0, 'Incluye pastillas cerámicas delanteras y aceite sintético', 'presencial', 'Mateo Villacís Paredes', now() - interval '1 hour', 3),
(2, 2, 'Presupuesto OT-1002 · Diagnóstico Electrónico', 'borrador', 0, 'Pendiente resultado de prueba de compresión y escáner', NULL, NULL, NULL, 4);
SELECT setval('quotes_id_seq', 2);

INSERT INTO quote_items (id, quote_id, service_id, part_id, item_type, description, qty, unit_price, part_cost, discount_pct, status) VALUES
(1, 1, 2, NULL, 'mano_obra', 'Cambio de Pastillas y Rectificación de Discos', 1, 55.00, 0, 0, 'aprobado'),
(2, 1, NULL, 3, 'repuesto', 'Juego Pastillas de Freno Cerámicas Delanteras', 1, 68.00, 38.00, 0, 'aprobado'),
(3, 1, 1, NULL, 'mano_obra', 'Mantenimiento Preventivo 10.000 km', 1, 45.00, 0, 0, 'aprobado'),
(4, 2, 3, NULL, 'mano_obra', 'Diagnóstico Computarizado OBD-II + Osciloscopio', 1, 35.00, 0, 0, 'propuesto');
SELECT setval('quote_items_id_seq', 4);

INSERT INTO commission_rules (mechanic_id, service_id, rule_type, value) VALUES
(3, NULL, 'porcentaje', 35),
(4, NULL, 'porcentaje', 40),
(3, 5, 'porcentaje_neto', 45);
