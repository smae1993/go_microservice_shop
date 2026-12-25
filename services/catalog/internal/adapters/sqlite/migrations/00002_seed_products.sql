-- +goose Up
INSERT INTO products (id, name, sku, unit_price, active) VALUES
    ('mouse', 'ماوس بی‌سیم', 'MOUSE-01', 5000000, 1),
    ('keyboard', 'کیبورد مکانیکی', 'KEY-01', 12000000, 1),
    ('headphone', 'هدفون', 'HEAD-01', 8500000, 1)
ON CONFLICT DO NOTHING;

-- +goose Down
DELETE FROM products WHERE id IN ('mouse', 'keyboard', 'headphone');
