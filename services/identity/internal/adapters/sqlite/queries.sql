-- name: CreateUser :exec
INSERT INTO users (id, email, password_hash, active)
VALUES (?, ?, ?, ?);

-- name: GetUserByEmail :one
SELECT id, email, password_hash, active
FROM users
WHERE email = ?;
