ALTER TABLE payments
    ADD COLUMN IF NOT EXISTS orderid TEXT NOT NULL DEFAULT '';

CREATE INDEX IF NOT EXISTS idx_payments_orderid
    ON payments(orderid);
