-- Pismo Transaction Service Schema V2
-- Adding available_credit_limit to accounts

-- Accounts table with new available_credit_limit column
CREATE TABLE IF NOT EXISTS accounts (
    account_id BIGSERIAL PRIMARY KEY,
    document_number VARCHAR(20) NOT NULL UNIQUE,
    available_credit_limit NUMERIC(12, 2) DEFAULT 0.00,  -- NEW COLUMN
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP
);

-- Create indexes for accounts
CREATE INDEX idx_accounts_document_number ON accounts(document_number);
CREATE INDEX idx_accounts_created_at ON accounts(created_at);

-- Operation Types table (static reference data)
CREATE TABLE IF NOT EXISTS operation_types (
    operation_type_id INT PRIMARY KEY,
    description VARCHAR(50) NOT NULL
);

-- Insert operation types (idempotent)
INSERT INTO operation_types (operation_type_id, description) VALUES
    (1, 'Normal Purchase'),
    (2, 'Purchase with installments'),
    (3, 'Withdrawal'),
    (4, 'Credit Voucher')
ON CONFLICT (operation_type_id) DO NOTHING;

-- Transactions table
CREATE TABLE IF NOT EXISTS transactions (
    transaction_id BIGSERIAL PRIMARY KEY,
    account_id BIGINT NOT NULL,
    operation_type_id INT NOT NULL,
    amount NUMERIC(12, 2) NOT NULL,
    event_date TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    CONSTRAINT fk_transactions_account
        FOREIGN KEY (account_id) REFERENCES accounts(account_id) ON DELETE CASCADE,
    CONSTRAINT fk_transactions_operation_type
        FOREIGN KEY (operation_type_id) REFERENCES operation_types(operation_type_id),
    CONSTRAINT chk_amount_sign CHECK (
        (operation_type_id IN (1, 2, 3) AND amount < 0) OR
        (operation_type_id = 4 AND amount > 0)
    )
);

-- Create indexes for transactions
CREATE INDEX idx_transactions_account_id ON transactions(account_id);
CREATE INDEX idx_transactions_event_date ON transactions(event_date DESC);
CREATE INDEX idx_transactions_operation_type ON transactions(operation_type_id);