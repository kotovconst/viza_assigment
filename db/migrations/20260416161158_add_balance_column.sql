-- Add balance column to transactions table
ALTER TABLE transactions ADD COLUMN balance NUMERIC(12, 2) NOT NULL DEFAULT 0.00;

-- Remove the default after adding the column
ALTER TABLE transactions ALTER COLUMN balance DROP DEFAULT;