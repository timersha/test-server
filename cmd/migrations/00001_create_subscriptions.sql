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

CREATE INDEX IF NOT EXISTS idx_subscriptions_created_at
ON subscriptions(id DESC);

CREATE INDEX IF NOT EXISTS idx_subscriptions_analytics
ON subscriptions (user_id, service_name, start_date);

-- +goose Down
DROP INDEX IF EXISTS idx_subscriptions_created_at;
DROP TABLE IF EXISTS subscriptions;
