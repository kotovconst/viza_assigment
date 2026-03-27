-- Modify "accounts" table
ALTER TABLE "accounts" ALTER COLUMN "document_number" TYPE bigint USING document_number::bigint;
