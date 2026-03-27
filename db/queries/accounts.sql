-- Accounts Queries

-- name: CreateAccount :one
INSERT INTO accounts (
    document_number
) VALUES (
    $1
)
RETURNING
    account_id as id,
    document_number,
    created_at,
    updated_at;

-- name: GetAccountByID :one
SELECT
    account_id as id,
    document_number,
    created_at,
    updated_at
FROM accounts
WHERE account_id = $1
LIMIT 1;

-- name: GetAccountByDocumentNumber :one
SELECT
    account_id as id,
    document_number,
    created_at,
    updated_at
FROM accounts
WHERE document_number = $1
LIMIT 1;

-- name: ExistsByDocumentNumber :one
SELECT EXISTS(
    SELECT 1 FROM accounts
    WHERE document_number = $1
);