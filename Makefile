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
up: ## Start all services (database only)
	@docker-compose up -d postgres
	@echo "$(GREEN)✓ Database started$(NC)"
 
.PHONY: up-all
up-all: ## Start all services including app
	@docker-compose --profile app up -d
	@echo "$(GREEN)✓ All services started$(NC)"

.PHONY: rebuild-all
rebuild-all: ## Rebuild and start all services including app
	@docker-compose --profile app up -d --build
	@echo "$(GREEN)✓ All services rebuilt and started$(NC)"

.PHONY: up-test
up-test: ## Start test database
	@docker-compose --profile test up -d
	@echo "$(GREEN)✓ Test database started$(NC)"

.PHONY: down
down: ## Stop all services
	@docker-compose --profile app --profile test down
	@echo "$(GREEN)✓ Services stopped$(NC)"

.PHONY: restart
restart: ## Restart all services
	@docker-compose restart
	@echo "$(GREEN)✓ Services restarted$(NC)"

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
.PHONY: test-all
test-all:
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


.PHONY: clean
clean: ## Remove all containers and volumes (fresh start)
	@docker-compose down -v
	@echo "$(GREEN)✓ Cleaned up all containers and volumes$(NC)"