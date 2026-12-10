-- Migraciones incrementales idempotentes para SIGO-Taller.
CREATE INDEX IF NOT EXISTS idx_quotes_order ON quotes (order_id);
CREATE INDEX IF NOT EXISTS idx_invoices_order ON invoices (order_id);
CREATE INDEX IF NOT EXISTS idx_notifications_customer ON notifications (customer_id, created_at DESC);
