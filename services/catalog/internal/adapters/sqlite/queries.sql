-- name: GetProduct :one
SELECT id, name, sku, unit_price, active
FROM products
WHERE id = ?;

-- name: ListProducts :many
SELECT id, name, sku, unit_price, active
FROM products
ORDER BY id;
