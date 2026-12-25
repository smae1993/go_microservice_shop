-- name: GetPaymentByOrderID :one
SELECT id, order_id, customer_id, amount, status, reference
FROM payments
WHERE order_id = ?;

-- name: GetPaymentByOrderIDAndCustomer :one
SELECT id, order_id, customer_id, amount, status, reference
FROM payments
WHERE order_id = ? AND customer_id = ?;

-- name: UpsertPayment :exec
INSERT INTO payments (id, order_id, customer_id, amount, status, reference)
VALUES (?, ?, ?, ?, ?, ?)
ON CONFLICT(order_id) DO UPDATE SET
    status = excluded.status,
    reference = excluded.reference;
