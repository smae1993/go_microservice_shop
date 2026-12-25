-- +goose Up
CREATE TABLE IF NOT EXISTS payments (
    id TEXT PRIMARY KEY,
    order_id TEXT NOT NULL UNIQUE,
    customer_id TEXT NOT NULL,
    amount INTEGER NOT NULL CHECK(amount >= 0),
    status TEXT NOT NULL,
    reference TEXT NOT NULL DEFAULT ''
);

-- +goose Down
DROP TABLE IF EXISTS payments;
