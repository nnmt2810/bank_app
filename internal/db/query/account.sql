-- name: CreateAccount :one
INSERT INTO accounts (user_id, currency)
VALUES ($1, $2)
RETURNING *;

-- name: ListAccounts :many
SELECT * FROM accounts WHERE user_id = $1 ORDER BY id;

-- name: GetAccount :one
SELECT * FROM accounts WHERE id = $1 AND user_id = $2;

-- name: AddAccountBalance :one
UPDATE accounts
SET balance = balance + sqlc.arg(amount)
WHERE id = sqlc.arg(id) AND user_id = sqlc.arg(user_id)
RETURNING *;

-- name: GetAccountForUpdate :one
SELECT * FROM accounts
WHERE id = $1
FOR NO KEY UPDATE;