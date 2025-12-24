CREATE TABLE IF NOT EXISTS orders (
    id          TEXT PRIMARY KEY,
    userid      TEXT NOT NULL,
    amount      BIGINT NOT NULL,
    description TEXT NOT NULL,
    status      TEXT NOT NULL,
    created_at  TIMESTAMPTZ NOT NULL,
    updated_at  TIMESTAMPTZ NOT NULL
);

CREATE TABLE IF NOT EXISTS order_outbox (
    id            BIGSERIAL PRIMARY KEY,
    aggregate_id  TEXT NOT NULL,
    event_type    TEXT NOT NULL,
    payload       JSONB NOT NULL,
    created_at    TIMESTAMPTZ NOT NULL,
    processed_at  TIMESTAMPTZ
);

CREATE INDEX IF NOT EXISTS idx_order_outbox_unprocessed
    ON order_outbox (processed_at, id);
