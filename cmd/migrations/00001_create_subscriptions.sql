-- +goose Up
CREATE TABLE IF NOT EXISTS subscriptions (
    id BIGSERIAL PRIMARY KEY,
    service_name VARCHAR(255) NOT NULL,
    price NUMERIC(10, 2) NOT NULL,
    user_id UUID NOT NULL,
    start_date TIMESTAMPTZ NOT NULL,
    end_date TIMESTAMPTZ NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_subscriptions_id
ON subscriptions(id DESC);

CREATE INDEX IF NOT EXISTS idx_subscriptions_summary
ON subscriptions (user_id, start_date, end_date, service_name);

-- +goose Down
DROP INDEX IF EXISTS idx_subscriptions_id;
DROP INDEX IF EXISTS idx_subscriptions_summary;
DROP TABLE IF EXISTS subscriptions;
