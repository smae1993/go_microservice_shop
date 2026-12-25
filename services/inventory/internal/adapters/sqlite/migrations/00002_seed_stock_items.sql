-- +goose Up
INSERT INTO stock_items (product_id, on_hand, reserved) VALUES
    ('mouse', 10, 0),
    ('keyboard', 5, 0),
    ('headphone', 8, 0)
ON CONFLICT DO NOTHING;

-- +goose Down
DELETE FROM stock_items WHERE product_id IN ('mouse', 'keyboard', 'headphone');
