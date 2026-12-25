-- name: GetReservation :one
SELECT order_id, status, reason
FROM reservations
WHERE order_id = ?;

-- name: ListReservationItems :many
SELECT product_id, quantity
FROM reservation_items
WHERE order_id = ?
ORDER BY product_id;

-- name: GetStockItem :one
SELECT product_id, on_hand, reserved
FROM stock_items
WHERE product_id = ?;

-- name: ListStockItems :many
SELECT product_id, on_hand, reserved
FROM stock_items
ORDER BY product_id;

-- name: UpdateStockItem :exec
UPDATE stock_items
SET on_hand = ?, reserved = ?
WHERE product_id = ?;

-- name: UpsertReservation :exec
INSERT INTO reservations (order_id, status, reason)
VALUES (?, ?, ?)
ON CONFLICT(order_id) DO UPDATE SET
    status = excluded.status,
    reason = excluded.reason;

-- name: InsertReservationItemIfAbsent :exec
INSERT INTO reservation_items (order_id, product_id, quantity)
VALUES (?, ?, ?)
ON CONFLICT DO NOTHING;
