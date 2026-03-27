-- Transactions Queries

-- name: CreateTransaction :one
INSERT INTO transactions (
    account_id,
    operation_type_id,
    amount
) VALUES (
    $1, $2, $3
)
RETURNING
    transaction_id as id,
    account_id,
    operation_type_id,
    amount::float8 as amount,
    event_date,
    created_at;

-- name: GetTransactionByID :one
SELECT
    transaction_id as id,
    account_id,
    operation_type_id,
    amount::float8 as amount,
    event_date,
    created_at
FROM transactions
WHERE transaction_id = $1
LIMIT 1;

-- name: GetTransactionsByAccountID :many
SELECT
    transaction_id as id,
    account_id,
    operation_type_id,
    amount::float8 as amount,
    event_date,
    created_at
FROM transactions
WHERE account_id = $1
ORDER BY event_date DESC
LIMIT $2
OFFSET $3;