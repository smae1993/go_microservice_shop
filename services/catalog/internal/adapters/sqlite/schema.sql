CREATE TABLE IF NOT EXISTS products (
    id TEXT PRIMARY KEY,
    name TEXT NOT NULL,
    sku TEXT NOT NULL UNIQUE,
    unit_price INTEGER NOT NULL CHECK(unit_price >= 0),
    active INTEGER NOT NULL
);

INSERT INTO products (id, name, sku, unit_price, active) VALUES
    ('mouse', 'ماوس بی‌سیم', 'MOUSE-01', 5000000, 1),
    ('keyboard', 'کیبورد مکانیکی', 'KEY-01', 12000000, 1),
    ('headphone', 'هدفون', 'HEAD-01', 8500000, 1)
ON CONFLICT DO NOTHING;
