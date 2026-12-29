-- name: CreateEntry :one
INSERT INTO entries (account_id, transfer_id, amount, balance_after)
VALUES ($1, $2, $3, $4)
RETURNING *;

-- name: ListEntries :many
SELECT e.id, e.amount, e.balance_after, e.created_at, e.transfer_id,
       t.from_account_id, t.to_account_id
FROM entries e
LEFT JOIN transfers t ON t.id = e.transfer_id
WHERE e.account_id = sqlc.arg(account_id)
  AND (sqlc.narg(before_id)::bigint IS NULL OR e.id < sqlc.narg(before_id))
ORDER BY e.id DESC
LIMIT sqlc.arg(page_limit);