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
- API: http://localhost:8080
- Swagger: http://localhost:8080/swagger/index.html

## API Endpoints

All responses use consistent format:

**Success:**
```json
{
  "success": true,
  "data": { ... }
}
```

**Error:**
```json
{
  "success": false,
  "error": {
    "code": "ERROR_CODE",
    "message": "Description"
  }
}
```

### Endpoints

```bash
# Create Account
POST /accounts
{"document_number": "12345678900"}

# Get Account
GET /accounts/{accountId}

# Create Transaction
POST /transactions
{
  "account_id": 1,
  "operation_type_id": 4,
  "amount": 123.45
}
```

## Transaction Rules

| ID | Type | Description | Amount Sign |
|----|------|-------------|-------------|
| 1 | COMPRA_A_VISTA | Cash Purchase | Negative (-) |
| 2 | COMPRA_PARCELADA | Installment Purchase | Negative (-) |
| 3 | SAQUE | Withdrawal | Negative (-) |
| 4 | PAGAMENTO | Payment | Positive (+) |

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
make test           # Test all API endpoints
```

## Development Workflow

1. **Modify schema:** Edit `db/schema/schema.sql`
2. **Check changes:** `make schema-diff`
3. **Create migration:** `make schema-new name=add_feature`
4. **Apply migration:** `make migrate-apply`
5. **Regenerate code:** `make generate`

## Project Structure

```
├── cmd/server/         # Application entry
├── internal/
│   ├── core/          # Domain & services
│   ├── handlers/      # HTTP handlers
│   └── config/        # Configuration
├── pkg/
│   ├── http/          # Response builder
│   └── sqlc/postgres/ # Generated DB code
├── db/
│   ├── migrations/    # Atlas migrations
│   ├── queries/       # SQL queries
│   └── schema/        # Database schema
└── docker-compose.yml # Docker config
```

## Tech Stack

- **Go 1.26** + Gin framework
- **PostgreSQL 16**
- **Atlas** (migrations)
- **sqlc** (type-safe SQL)
- **Docker & Docker Compose**
- **Swagger** (API docs)