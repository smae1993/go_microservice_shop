CREATE TABLE IF NOT EXISTS stock_items (
    product_id TEXT PRIMARY KEY,
    on_hand INTEGER NOT NULL CHECK(on_hand >= 0),
    reserved INTEGER NOT NULL CHECK(reserved >= 0 AND reserved <= on_hand)
);

CREATE TABLE IF NOT EXISTS reservations (
    order_id TEXT PRIMARY KEY,
    status TEXT NOT NULL,
    reason TEXT NOT NULL DEFAULT ''
);

CREATE TABLE IF NOT EXISTS reservation_items (
    order_id TEXT NOT NULL REFERENCES reservations(order_id),
    product_id TEXT NOT NULL,
    quantity INTEGER NOT NULL CHECK(quantity > 0),
    PRIMARY KEY(order_id, product_id)
);

INSERT INTO stock_items (product_id, on_hand, reserved) VALUES
    ('mouse', 10, 0),
    ('keyboard', 5, 0),
    ('headphone', 8, 0)
ON CONFLICT DO NOTHING;
