# Pismo Transaction Service

A REST API service for managing accounts and transactions with automatic balance tracking.

## Quick Start

```bash
# Complete setup (Docker, migrations, code generation)
make setup

# Or just start existing services
make up
```

Service endpoints:

- API: <http://localhost:8080>
- Swagger: <http://localhost:8080/swagger/index.html>

## Essential Commands

```bash
# Service Management
make setup          # Complete project setup
make up             # Start services
make down           # Stop services
make restart        # Restart services
make logs           # View application logs
make clean          # Fresh start (removes data)

# Development
make schema-diff    # Check schema differences
make schema-new     # Create migration (name=xxx)
make migrate-apply  # Apply migrations
make generate       # Regenerate Go code & docs

# Testing
make test-all       # Run all tests (unit + integration)
```

## VS Code Integration

The project includes comprehensive VS Code configurations for development:

### Debug Configurations

- **Debug Server** - Launch the server with debugger attached
- **Debug All Tests** - Debug all tests with verbose output
- **Debug Current Test** - Debug selected test function
- **Attach to Process** - Attach debugger to running process

### Task Automation

All Makefile commands are available as VS Code tasks:

- **Setup/Build**: Project setup, code generation
- **Services**: Start/stop/restart Docker services
- **Database**: Migrations, schema management
- **Testing**: Run all tests with a single command
- **Logs**: View application logs

Access tasks via:
- Command Palette: `Cmd/Ctrl + Shift + P` → "Tasks: Run Task"
- Terminal → Run Task menu

### Recommended Extensions

The workspace recommends essential extensions:
- Go language support
- Docker integration
- PostgreSQL tools
- API documentation viewers

## Development Workflow

1. **Modify schema:** Edit `db/schema/schema.sql`
2. **Check changes:** `make schema-diff`
3. **Create migration:** `make schema-new name=add_feature`
4. **Apply migration:** `make migrate-apply`
5. **Regenerate code:** `make generate`

## Project Structure

```
├── cmd/server/         # Application entry point
├── internal/
│   ├── core/          # Business logic layer
│   │   ├── domain/    # Entities & business rules
│   │   │   └── tests/ # Domain unit tests
│   │   ├── ports/     # Service interfaces
│   │   └── services/  # Application services
│   │       └── test/  # Service integration tests
│   ├── handlers/      # HTTP handlers
│   │   └── test/      # Handler tests
│   ├── middleware/    # HTTP middleware
│   └── config/        # Configuration
├── pkg/
│   ├── http/          # Response builder & error codes
│   └── sqlc/postgres/ # Generated database code
├── db/
│   ├── migrations/    # Atlas migrations
│   ├── queries/       # SQL queries for sqlc
│   └── schema/        # Database schema
├── docs/              # API documentation
├── .vscode/           # VS Code configurations
└── docker-compose.yml # Docker services
```

For detailed structure see [PROJECT_STRUCTURE.md](./PROJECT_STRUCTURE.md)

## Tech Stack

- **Go 1.26** + Gin framework
- **PostgreSQL 16**
- **Atlas** (migrations)
- **sqlc** (type-safe SQL)
- **Docker & Docker Compose**
- **Swagger** (API docs)
