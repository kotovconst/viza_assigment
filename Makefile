.PHONY: help
help: ## Show this help message
	@echo "Usage: make [target]"
	@echo ""
	@echo "Available targets:"
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | awk 'BEGIN {FS = ":.*?## "}; {printf "  %-20s %s\n", $$1, $$2}'

# ==================== Docker Commands ====================
.PHONY: up
up: ## Start all services with Docker
	cd docker && docker-compose up -d --build

.PHONY: down
down: ## Stop all services
	cd docker && docker-compose down

.PHONY: clean
clean: ## Stop services and remove volumes (fresh start)
	cd docker && docker-compose down -v

.PHONY: logs
logs: ## View application logs
	docker logs pismo-app -f

.PHONY: restart
restart: down up ## Restart all services

# ==================== Database Commands ====================
.PHONY: db-console
db-console: ## Connect to PostgreSQL console
	docker exec -it pismo-postgres psql -U pismo -d pismo_transactions

.PHONY: schema-edit
schema-edit: ## Edit the database schema
	@echo "Opening schema file..."
	@echo "Edit db/schema/schema.sql then run 'make schema-apply'"
	@$$EDITOR db/schema/schema.sql || code db/schema/schema.sql || vim db/schema/schema.sql

.PHONY: schema-apply
schema-apply: ## Apply schema changes and generate migration
	@read -p "Enter migration name: " name; \
	atlas migrate diff $$name \
		--env local \
		--to file://db/schema/schema.sql \
		--dir file://db/migrations \
		--format atlas
	@echo "Migration created! Run 'make migrate-hash' to update checksums"

.PHONY: migrate-hash
migrate-hash: ## Update migration checksums
	atlas migrate hash --env local

.PHONY: migrate-status
migrate-status: ## Check migration status
	docker exec pismo-app atlas migrate status --env local

.PHONY: migrate-apply
migrate-apply: ## Apply pending migrations
	docker exec pismo-app atlas migrate apply --env local

# ==================== SQL Query Generation ====================
.PHONY: sqlc-edit
sqlc-edit: ## Edit SQL queries for sqlc
	@echo "Opening queries file..."
	@echo "Edit db/queries/*.sql then run 'make sqlc-gen'"
	@$$EDITOR db/queries/ || code db/queries/ || vim db/queries/

.PHONY: sqlc-gen
sqlc-gen: ## Generate Go code from SQL queries
	sqlc generate
	@echo "SQL code generated in pkg/sqlc/postgres/"

.PHONY: sqlc-new
sqlc-new: ## Create a new query file
	@read -p "Enter query file name (without .sql): " name; \
	touch db/queries/$$name.sql; \
	echo "Created db/queries/$$name.sql"; \
	echo "Add your queries then run 'make sqlc-gen'"

# ==================== Development Commands ====================
.PHONY: run
run: ## Run application locally (requires local PostgreSQL)
	go run cmd/server/main.go

.PHONY: build
build: ## Build the application binary
	go build -o bin/server cmd/server/main.go

.PHONY: test
test: ## Run tests
	go test ./...

.PHONY: swagger
swagger: ## Generate/update Swagger documentation
	swag init -g cmd/server/main.go -o docs
	@echo "Swagger UI available at: http://localhost:8080/swagger/index.html"

.PHONY: deps
deps: ## Download and tidy dependencies
	go mod download
	go mod tidy

# ==================== Combined Workflows ====================
.PHONY: dev-setup
dev-setup: deps sqlc-gen swagger ## Setup development environment

.PHONY: schema-update
schema-update: schema-apply migrate-hash migrate-apply sqlc-gen ## Full schema update workflow
	@echo "Schema updated! Restart the app to see changes"

.PHONY: fresh
fresh: clean up ## Clean start with fresh database
	@echo "Fresh environment started!"

# ==================== Example Workflows ====================
.PHONY: example-schema-change
example-schema-change: ## Show example of making schema changes
	@echo "Example workflow for schema changes:"
	@echo "1. make schema-edit        # Edit db/schema/schema.sql"
	@echo "2. make schema-apply       # Generate migration from changes"
	@echo "3. make migrate-hash       # Update checksums"
	@echo "4. make restart            # Restart to apply migrations"
	@echo ""
	@echo "Or use: make schema-update # To do all steps at once"

.PHONY: example-new-query
example-new-query: ## Show example of adding new queries
	@echo "Example workflow for adding queries:"
	@echo "1. make sqlc-new           # Create new query file"
	@echo "2. make sqlc-edit          # Edit the query file"
	@echo "3. make sqlc-gen           # Generate Go code"
	@echo "4. make restart            # Restart to use new code"