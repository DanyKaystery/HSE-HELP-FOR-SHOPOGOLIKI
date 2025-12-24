CREATE TABLE IF NOT EXISTS order_inbox (
    id            BIGSERIAL PRIMARY KEY,
    message_id    TEXT NOT NULL,
    aggregate_id  TEXT NOT NULL,
    event_type    TEXT NOT NULL,
    payload       JSONB NOT NULL,
    created_at    TIMESTAMPTZ NOT NULL,
    processed_at  TIMESTAMPTZ,
    UNIQUE (message_id)
);

CREATE INDEX IF NOT EXISTS idx_order_inbox_unprocessed
    ON order_inbox (processed_at, id);
