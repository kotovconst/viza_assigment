-- Transactions Queries

-- name: CreateTransaction :one
INSERT INTO transactions (
    account_id,
    operation_type_id,
    amount,
    balance
) VALUES (
    $1, $2, $3, $4
)
RETURNING
    transaction_id as id,
    account_id,
    operation_type_id,
    amount::float8 as amount,
    balance::float8 as balance,
    event_date,
    created_at;

-- name: GetTransactionByID :one
SELECT
    transaction_id as id,
    account_id,
    operation_type_id,
    amount::float8 as amount,
    balance::float8 as balance,
    event_date,
    created_at
FROM transactions
WHERE transaction_id = $1
LIMIT 1;

-- name: GetTransactionUser :one
SELECT
    a.account_id,
    a.document_number,
    t.transaction_id as id
FROM accounts as a 
LEFT JOIN transactions as t ON t.account_id = a.account_id
WHERE a.account_id = $1
LIMIT 1;

-- name: GetTransactionsByAccountID :many
SELECT
    transaction_id as id,
    account_id,
    operation_type_id,
    amount::float8 as amount,
    balance::float8 as balance,
    event_date,
    created_at
FROM transactions
WHERE account_id = $1
ORDER BY event_date DESC
LIMIT $2
OFFSET $3;

-- name: GetUserTransactionToPayByAccountId :one
SELECT
    transaction_id as id,
    account_id,
    operation_type_id,
    amount::float8 as amount,
    balance::float8 as balance,
    event_date,
    created_at
FROM transactions
WHERE account_id = $1
    AND balance < 0
ORDER BY event_date ASC
LIMIT 1;

-- name: UpdateTransactionBalance :one
UPDATE transactions
SET balance = $2
WHERE transaction_id = $1
RETURNING
    transaction_id as id,
    account_id,
    operation_type_id,
    amount::float8 as amount,
    balance::float8 as balance,
    event_date,
    created_at;
