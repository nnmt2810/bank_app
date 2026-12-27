-- name: CreateEntry :one
INSERT INTO entries (account_id, transfer_id, amount, balance_after)
VALUES ($1, $2, $3, $4)
RETURNING *;