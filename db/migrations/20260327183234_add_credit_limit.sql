-- Modify "accounts" table
ALTER TABLE "accounts" ADD COLUMN "available_credit_limit" numeric(12,2) NULL DEFAULT 0.00;
