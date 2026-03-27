# Pismo Transaction Service

A REST API service for managing accounts and transactions with automatic balance tracking.

## Quick Start

```bash
# Start all services
make up

# View Swagger documentation
# Open http://localhost:8080/swagger/index.html
```

## Transaction Workflow

### Operation Types
- **1 - COMPRA A VISTA** (Cash Purchase): Amount is converted to negative
- **2 - COMPRA PARCELADA** (Installment Purchase): Amount is converted to negative
- **3 - SAQUE** (Withdrawal): Amount is converted to negative
- **4 - PAGAMENTO** (Payment): Amount remains positive

### Example Flow
```bash
# 1. Create an account
curl -X POST http://localhost:8080/accounts \
  -H "Content-Type: application/json" \
  -d '{"document_number": "12345678900"}'

# 2. Make a purchase (amount becomes negative)
curl -X POST http://localhost:8080/transactions \
  -H "Content-Type: application/json" \
  -d '{"account_id": 1, "operation_type_id": 1, "amount": 50.00}'
# Result: amount = -50.00

# 3. Make a payment (amount stays positive)
curl -X POST http://localhost:8080/transactions \
  -H "Content-Type: application/json" \
  -d '{"account_id": 1, "operation_type_id": 4, "amount": 100.00}'
# Result: amount = 100.00
```

## Tech Stack
- **Go 1.26** with Gin framework
- **PostgreSQL** database
- **Atlas** for migrations
- **sqlc** for type-safe SQL
- **Docker** & **Docker Compose**
- **Air** for hot reload

## Development with Makefile

### Basic Commands
```bash
make help              # Show all available commands
make up                # Start all services
make down              # Stop all services
make restart           # Restart all services
make logs              # View application logs
make clean             # Clean start (removes database)
make db-console        # Connect to PostgreSQL console
```

### Schema Changes Workflow
```bash
# 1. Edit the schema
make schema-edit       # Opens db/schema/schema.sql

# 2. Generate migration from changes
make schema-apply      # Creates migration file

# 3. Update checksums
make migrate-hash      # Updates migration checksums

# 4. Apply to database
make restart           # Restarts app (applies migrations on startup)

# Or do it all at once:
make schema-update     # Complete schema update workflow
```

### Adding New Queries
```bash
# 1. Create new query file
make sqlc-new          # Creates db/queries/[name].sql

# 2. Edit queries
make sqlc-edit         # Opens query files

# 3. Generate Go code
make sqlc-gen          # Generates code in pkg/sqlc/postgres/

# 4. Restart application
make restart           # Apply changes
```

### Swagger Documentation
```bash
make swagger           # Update Swagger docs
# Then open http://localhost:8080/swagger/index.html
```

## Project Structure
```
├── cmd/server/         # Application entry point
├── internal/           # Business logic
│   ├── core/          # Domain and services
│   ├── handlers/      # HTTP handlers
│   └── config/        # Configuration
├── pkg/sqlc/postgres/ # Generated database code
├── db/                # Database files
│   ├── migrations/    # Atlas migrations
│   ├── queries/       # SQL queries for sqlc
│   └── schema/        # Database schema
├── docs/              # Swagger documentation
├── docker-compose.yml # Docker services
└── Dockerfile         # Application container
```