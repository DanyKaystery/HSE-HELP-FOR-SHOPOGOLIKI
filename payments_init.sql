CREATE TABLE IF NOT EXISTS payments (
    id TEXT PRIMARY KEY,
    orderid TEXT NOT NULL DEFAULT '',
    userid TEXT NOT NULL,
    amount BIGINT NOT NULL,
    description TEXT NOT NULL,
    status TEXT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL,
    updated_at TIMESTAMPTZ NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_payments_orderid
    ON payments(orderid);

CREATE TABLE IF NOT EXISTS accounts (
    userid TEXT PRIMARY KEY,
    balance BIGINT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL,
    updated_at TIMESTAMPTZ NOT NULL
);

CREATE TABLE IF NOT EXISTS payment_inbox (
    id BIGSERIAL PRIMARY KEY,
    message_id TEXT NOT NULL,
    aggregate_id TEXT NOT NULL,
    event_type TEXT NOT NULL,
    payload JSONB NOT NULL,
    created_at TIMESTAMPTZ NOT NULL,
    processed_at TIMESTAMPTZ,
    UNIQUE (message_id)
);

CREATE TABLE IF NOT EXISTS payment_outbox (
    id BIGSERIAL PRIMARY KEY,
    aggregate_id TEXT NOT NULL,
    event_type TEXT NOT NULL,
    payload JSONB NOT NULL,
    created_at TIMESTAMPTZ NOT NULL,
    processed_at TIMESTAMPTZ
);

CREATE INDEX IF NOT EXISTS idx_payment_inbox_unprocessed
    ON payment_inbox (processed_at, id);

CREATE INDEX IF NOT EXISTS idx_payment_outbox_unprocessed
    ON payment_outbox (processed_at, id);
