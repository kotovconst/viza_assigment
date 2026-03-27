-- Create "accounts" table
CREATE TABLE "accounts" (
  "account_id" bigserial NOT NULL,
  "document_number" character varying(20) NOT NULL,
  "created_at" timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP,
  "updated_at" timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP,
  PRIMARY KEY ("account_id"),
  CONSTRAINT "accounts_document_number_key" UNIQUE ("document_number")
);
-- Create index "idx_accounts_created_at" to table: "accounts"
CREATE INDEX "idx_accounts_created_at" ON "accounts" ("created_at");
-- Create index "idx_accounts_document_number" to table: "accounts"
CREATE INDEX "idx_accounts_document_number" ON "accounts" ("document_number");
-- Create "operation_types" table
CREATE TABLE "operation_types" (
  "operation_type_id" integer NOT NULL,
  "description" character varying(50) NOT NULL,
  PRIMARY KEY ("operation_type_id")
);
-- Create "transactions" table
CREATE TABLE "transactions" (
  "transaction_id" bigserial NOT NULL,
  "account_id" bigint NOT NULL,
  "operation_type_id" integer NOT NULL,
  "amount" numeric(12,2) NOT NULL,
  "event_date" timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP,
  "created_at" timestamp NOT NULL DEFAULT CURRENT_TIMESTAMP,
  PRIMARY KEY ("transaction_id"),
  CONSTRAINT "fk_transactions_account" FOREIGN KEY ("account_id") REFERENCES "accounts" ("account_id") ON UPDATE NO ACTION ON DELETE CASCADE,
  CONSTRAINT "fk_transactions_operation_type" FOREIGN KEY ("operation_type_id") REFERENCES "operation_types" ("operation_type_id") ON UPDATE NO ACTION ON DELETE NO ACTION,
  CONSTRAINT "chk_amount_sign" CHECK (((operation_type_id = ANY (ARRAY[1, 2, 3])) AND (amount < (0)::numeric)) OR ((operation_type_id = 4) AND (amount > (0)::numeric)))
);
-- Create index "idx_transactions_account_id" to table: "transactions"
CREATE INDEX "idx_transactions_account_id" ON "transactions" ("account_id");
-- Create index "idx_transactions_event_date" to table: "transactions"
CREATE INDEX "idx_transactions_event_date" ON "transactions" ("event_date" DESC);
-- Create index "idx_transactions_operation_type" to table: "transactions"
CREATE INDEX "idx_transactions_operation_type" ON "transactions" ("operation_type_id");
