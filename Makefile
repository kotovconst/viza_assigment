# Variables
DB_URL := postgres://pismo:pismo_pass@localhost:5435/pismo_transactions?search_path=public&sslmode=disable

# Colors for output
GREEN := \033[0;32m
YELLOW := \033[1;33m
RED := \033[0;31m
NC := \033[0m # No Color

.PHONY: help
help: ## Show this help message
	@echo "$(GREEN)Pismo Transaction Service$(NC)"
	@echo ""
	@echo "$(YELLOW)Available commands:$(NC)"
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | sort | awk 'BEGIN {FS = ":.*?## "}; {printf "  $(GREEN)%-20s$(NC) %s\n", $$1, $$2}'

# Main Commands

.PHONY: setup
setup: ## Complete project setup from scratch
	@echo "$(GREEN)🚀 Starting complete project setup...$(NC)"
	@echo ""
	@echo "$(YELLOW)[1/4] Starting Docker containers...$(NC)"
	@docker-compose up -d --build
	@sleep 5  # Wait for database to be ready
	@echo "$(GREEN)✓ Docker containers running$(NC)"
	@echo ""
	@echo "$(YELLOW)[2/4] Installing Go dependencies...$(NC)"
	@go mod download
	@go mod tidy
	@echo "$(GREEN)✓ Dependencies installed$(NC)"
	@echo ""
	@echo "$(YELLOW)[3/4] Generating Go code from SQL...$(NC)"
	@sqlc generate
	@echo "$(GREEN)✓ Go code generated$(NC)"
	@echo ""
	@echo "$(YELLOW)[4/4] Generating Swagger docs...$(NC)"
	@swag init -g cmd/server/main.go -o docs
	@echo "$(GREEN)✓ Swagger docs generated$(NC)"
	@echo ""
	@echo "$(GREEN)🎉 Setup complete!$(NC)"
	@echo ""
	@echo "$(YELLOW)Service is running at:$(NC)"
	@echo "  • API:     http://localhost:8080"
	@echo "  • Swagger: http://localhost:8080/swagger/index.html"
	@echo "  • DB:      localhost:5435"

.PHONY: up
up: ## Start all services
	@docker-compose up -d
	@echo "$(GREEN)✓ Services started$(NC)"

.PHONY: down
down: ## Stop all services
	@docker-compose down
	@echo "$(GREEN)✓ Services stopped$(NC)"

.PHONY: restart
restart: ## Restart all services
	@docker-compose restart
	@echo "$(GREEN)✓ Services restarted$(NC)"

.PHONY: logs
logs: ## Show application logs
	@docker logs -f pismo-app

.PHONY: db-logs
db-logs: ## Show database logs
	@docker logs -f pismo-postgres

# Schema & Code Generation

.PHONY: schema-diff
schema-diff: ## Check differences between schema file and database
	@echo "$(YELLOW)Checking schema differences...$(NC)"
	@atlas schema diff \
		--env dev \
		--from file://db/schema/schema.sql \
		--to "$(DB_URL)"

.PHONY: schema-new
schema-new: ## Create new migration from schema (use: make schema-new name=add_column)
	@if [ -z "$(name)" ]; then \
		echo "$(RED)Error: Please provide a migration name$(NC)"; \
		echo "Usage: make schema-new name=your_migration_name"; \
		exit 1; \
	fi
	@echo "$(YELLOW)Creating new migration: $(name)...$(NC)"
	@atlas migrate diff $(name) \
		--env local \
		--to file://db/schema/schema.sql
	@echo "$(GREEN)✓ Migration created$(NC)"
	@echo "Run 'make migrate-apply' to apply it"

.PHONY: migrate-apply
migrate-apply: ## Apply pending migrations to database
	@echo "$(YELLOW)Applying migrations...$(NC)"
	@atlas migrate apply --env dev --dir file://db/migrations --revisions-schema atlas_schema_revisions
	@echo "$(GREEN)✓ Migrations applied$(NC)"

.PHONY: migrate-status
migrate-status: ## Check migration status
	@echo "$(YELLOW)Checking migration status...$(NC)"
	@atlas migrate status --env dev --dir file://db/migrations --revisions-schema atlas_schema_revisions

.PHONY: generate
generate: ## Regenerate Go code and Swagger docs
	@echo "$(YELLOW)[1/3] Generating SQL code...$(NC)"
	@sqlc generate
	@echo "$(GREEN)✓ SQL code generated$(NC)"
	@echo ""
	@echo "$(YELLOW)[2/3] Generating Swagger docs...$(NC)"
	@swag init -g cmd/server/main.go -o docs 2>&1 | grep -v "warning: failed to get package name" || true
	@echo "$(GREEN)✓ Swagger docs generated$(NC)"
	@echo ""
	@echo "$(YELLOW)[3/3] Restarting application...$(NC)"
	@docker-compose restart app
	@echo "$(GREEN)✓ Application restarted$(NC)"

# Testing

.PHONY: test-unit
test-unit: ## Run unit tests
	@echo "$(YELLOW)Running unit tests...$(NC)"
	@go test -v -race -cover ./internal/core/domain/...
	@echo "$(GREEN)✓ Unit tests completed$(NC)"

.PHONY: test-integration
test-integration: ## Run integration tests
	@echo "$(YELLOW)Running integration tests...$(NC)"
	@go test -v -race -cover ./internal/core/services/... ./internal/handlers/...
	@echo "$(GREEN)✓ Integration tests completed$(NC)"

.PHONY: test-all
test-all: ## Run all tests with coverage
	@echo "$(YELLOW)Running all tests with coverage...$(NC)"
	@go test -v -race -coverprofile=coverage.out ./...
	@echo "$(GREEN)✓ All tests completed$(NC)"
	@echo ""
	@echo "$(YELLOW)Coverage report:$(NC)"
	@go tool cover -func=coverage.out

.PHONY: test-coverage
test-coverage: test-all ## Run tests and open coverage report in browser
	@echo "$(YELLOW)Opening coverage report in browser...$(NC)"
	@go tool cover -html=coverage.out

.PHONY: test-env-up
test-env-up: ## Start test environment (test database)
	@echo "$(YELLOW)Starting test environment...$(NC)"
	@docker-compose -f docker-compose.test.yml up -d
	@echo "$(GREEN)✓ Test environment started$(NC)"
	@echo "Test database available at localhost:5436"

.PHONY: test-env-down
test-env-down: ## Stop test environment
	@echo "$(YELLOW)Stopping test environment...$(NC)"
	@docker-compose -f docker-compose.test.yml down
	@echo "$(GREEN)✓ Test environment stopped$(NC)"

.PHONY: test-env-clean
test-env-clean: ## Clean test environment (remove volumes)
	@echo "$(YELLOW)Cleaning test environment...$(NC)"
	@docker-compose -f docker-compose.test.yml down -v
	@echo "$(GREEN)✓ Test environment cleaned$(NC)"

.PHONY: test-migrate
test-migrate: ## Run migrations on test database
	@echo "$(YELLOW)Running migrations on test database...$(NC)"
	@atlas migrate apply --env test --dir file://db/migrations --revisions-schema atlas_schema_revisions
	@echo "$(GREEN)✓ Test migrations applied$(NC)"

# Development

.PHONY: test
test: ## Test API endpoints (quick API test)
	@echo "$(YELLOW)Testing API endpoints...$(NC)"
	@echo ""
	@echo "Creating account..."
	@curl -s -X POST http://localhost:8080/accounts \
		-H "Content-Type: application/json" \
		-d '{"document_number": "12345678901"}' | jq
	@echo ""
	@echo "Getting account..."
	@curl -s http://localhost:8080/accounts/1 | jq
	@echo ""
	@echo "Creating transaction..."
	@curl -s -X POST http://localhost:8080/transactions \
		-H "Content-Type: application/json" \
		-d '{"account_id": 1, "operation_type_id": 4, "amount": 100.00}' | jq

.PHONY: clean
clean: ## Remove all containers and volumes (fresh start)
	@docker-compose down -v
	@echo "$(GREEN)✓ Cleaned up all containers and volumes$(NC)"