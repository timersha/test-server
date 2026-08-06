-- +goose Up
-- +goose StatementBegin
DO $$
DECLARE
    user_alice UUID := '9b1deb4d-3b7d-4bad-9bdd-2b0d7b3dcb6d';
    user_bob   UUID := 'e3810ad8-6080-496f-bfd6-68b209e73ef5';
BEGIN
    INSERT INTO subscriptions (service_name, price, user_id, start_date, end_date) VALUES
    ('Netflix', 15, user_alice, '2026-01-01T00:00:00Z', '2026-02-01T00:00:00Z'),
    ('Netflix', 15, user_alice, '2026-02-01T00:00:00Z', '2026-03-01T00:00:00Z'),
    ('Spotify', 11, user_alice, '2026-01-15T00:00:00Z', '2026-02-15T00:00:00Z'),
    ('AWS Cloud', 142, user_alice, '2026-03-01T00:00:00Z', '2026-04-01T00:00:00Z');

    INSERT INTO subscriptions (service_name, price, user_id, start_date, end_date) VALUES
    ('Netflix', 15, user_bob, '2026-01-01T00:00:00Z', '2026-02-01T00:00:00Z'),
    ('ChatGPT Plus', 20, user_bob, '2026-02-10T00:00:00Z', '2026-03-10T00:00:00Z');
END $$;
-- +goose StatementEnd
