-- +goose Up
CREATE TABLE IF NOT EXISTS products (
    id TEXT PRIMARY KEY,
    name TEXT NOT NULL,
    sku TEXT NOT NULL UNIQUE,
    unit_price INTEGER NOT NULL CHECK(unit_price >= 0),
    active INTEGER NOT NULL
);

-- +goose Down
DROP TABLE IF EXISTS products;
