-- name: GetOrderByID :one
SELECT id, customer_id, status, total, payment_ready, reason
FROM orders
WHERE id = ?;

-- name: GetOrderByIDAndCustomer :one
SELECT id, customer_id, status, total, payment_ready, reason
FROM orders
WHERE id = ? AND customer_id = ?;

-- name: ListOrdersByCustomer :many
SELECT id, customer_id, status, total, payment_ready, reason
FROM orders
WHERE customer_id = ?
ORDER BY created_at DESC
LIMIT 50;

-- name: ListOrderItemsByOrderID :many
SELECT product_id, name, unit_price, quantity
FROM order_items
WHERE order_id = ?
ORDER BY product_id;

-- name: FindOrderRequest :one
SELECT id, request_hash
FROM orders
WHERE customer_id = ? AND request_key = ?;

-- name: InsertOrderIfAbsent :execresult
INSERT INTO orders (id, customer_id, request_key, request_hash, status, total)
VALUES (?, ?, ?, ?, ?, ?)
ON CONFLICT(customer_id, request_key) DO NOTHING;

-- name: InsertOrderItem :exec
INSERT INTO order_items (order_id, product_id, name, unit_price, quantity)
VALUES (?, ?, ?, ?, ?);

-- name: InsertOrderEventIfAbsent :exec
INSERT INTO order_events (order_id, kind)
VALUES (?, ?)
ON CONFLICT DO NOTHING;

-- name: UpdateOrder :exec
UPDATE orders
SET status = ?, payment_ready = ?, reason = ?
WHERE id = ?;
