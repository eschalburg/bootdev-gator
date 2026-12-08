-- name: CreateUser :one
INSERT INTO users ("name") VALUES ($1) RETURNING id, "name", created_at, updated_at;

-- name: GetUser :one
SELECT id, "name", created_at, updated_at FROM users WHERE "name" = $1;

-- name: GetUserByID :one
SELECT id, "name", created_at, updated_at FROM users WHERE id = $1;

-- name: DeleteUsers :exec
DELETE FROM users;

-- name: ListUsers :many
SELECT id, "name", created_at, updated_at FROM users;