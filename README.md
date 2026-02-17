# Product Catalog Service

A simplified Product Catalog Service implementing Domain-Driven Design (DDD) and Clean Architecture principles in Go.

## Architecture Overview

This service follows a layered architecture with clear separation of concerns:

```
┌─────────────────────────────────────────────────────────────┐
│                    Transport Layer (gRPC)                   │
├─────────────────────────────────────────────────────────────┤
│                    Application Layer                        │
│              (Use Cases / Queries / DTOs)                   │
├─────────────────────────────────────────────────────────────┤
│                     Domain Layer                            │
│        (Aggregates / Value Objects / Domain Events)         │
├─────────────────────────────────────────────────────────────┤
│                   Infrastructure Layer                      │
│           (Repositories / Database / External Services)     │
└─────────────────────────────────────────────────────────────┘
```

### Key Patterns Implemented

1. **Domain Purity**: The domain layer has no external dependencies (no `context.Context`, no database imports)
2. **CQRS**: Commands go through domain aggregates; queries can bypass domain for optimization
3. **Golden Mutation Pattern**: Load → Domain logic → Build plan → Repository returns mutations → Use case applies plan
4. **Transactional Outbox**: Domain events are stored atomically with aggregate changes
5. **Change Tracking**: Only modified fields are persisted to the database

## Project Structure

```
product-catalog-service/
├── cmd/server/main.go           # Service entry point
├── internal/
│   ├── app/product/
│   │   ├── domain/              # Pure business logic
│   │   │   ├── product.go       # Product aggregate
│   │   │   ├── money.go         # Money value object
│   │   │   ├── discount.go      # Discount value object
│   │   │   ├── change_tracker.go
│   │   │   ├── domain_events.go
│   │   │   └── domain_errors.go
│   │   ├── usecases/            # Command handlers
│   │   ├── queries/             # Query handlers
│   │   ├── contracts/           # Repository interfaces
│   │   └── repo/                # Spanner implementation
│   ├── models/                  # Database models
│   ├── transport/grpc/          # gRPC handlers
│   ├── services/                # DI container
│   └── pkg/                     # Shared utilities
├── proto/product/v1/            # Protocol Buffers definitions
├── migrations/                  # Database schema
├── tests/e2e/                   # End-to-end tests
├── docker-compose.yml           # Spanner emulator setup
└── Makefile                     # Build automation
```

## Prerequisites

- Go 1.21+
- Docker
- Protocol Buffers compiler (`protoc`)
- gRPC Go plugins

## Getting Started

### 1. Start Spanner Emulator

```bash
make emulator-up
```

This starts the Cloud Spanner emulator using Docker.

### 2. Setup Database

```bash
# Set emulator environment variable
export SPANNER_EMULATOR_HOST=localhost:9010

# Create instance and database
make setup-db

# Run migrations
make migrate
```

### 3. Generate Proto Files

```bash
export PATH=$PATH:$(go env GOPATH)/bin
make proto
```

### 4. Run Tests

```bash
# Run unit tests (domain layer)
go test ./internal/app/product/domain/... -v

# Run E2E tests (requires emulator)
export SPANNER_EMULATOR_HOST=localhost:9010
make test-e2e
```

### 5. Start the Server

```bash
export SPANNER_EMULATOR_HOST=localhost:9010
make run
```

The gRPC server starts on port `50051` by default.

## API Reference

### Commands

| RPC | Description |
|-----|-------------|
| `CreateProduct` | Create a new product |
| `UpdateProduct` | Update product details |
| `ActivateProduct` | Activate a product |
| `DeactivateProduct` | Deactivate a product |
| `ArchiveProduct` | Soft delete a product |
| `ApplyDiscount` | Apply a percentage discount |
| `RemoveDiscount` | Remove active discount |

### Queries

| RPC | Description |
|-----|-------------|
| `GetProduct` | Get product by ID with effective price |
| `ListProducts` | List products with pagination and filtering |

### Example Usage with grpcurl

```bash
# Create a product
grpcurl -plaintext -d '{
  "name": "Wireless Headphones",
  "description": "High-quality wireless headphones",
  "category": "electronics",
  "base_price": {"numerator": 9999, "denominator": 100}
}' localhost:50051 product.v1.ProductService/CreateProduct

# Get product
grpcurl -plaintext -d '{"product_id": "uuid-here"}' \
  localhost:50051 product.v1.ProductService/GetProduct

# Apply discount
grpcurl -plaintext -d '{
  "product_id": "uuid-here",
  "discount_percent": "20",
  "start_date": "2024-01-01T00:00:00Z",
  "end_date": "2024-12-31T23:59:59Z"
}' localhost:50051 product.v1.ProductService/ApplyDiscount
```

## Design Decisions

### 1. Money Representation

Money is stored as numerator/denominator pairs using `*big.Rat` for precise decimal arithmetic without floating-point errors.

```go
// $19.99 is stored as 1999/100
price, _ := domain.NewMoney(1999, 100)
```

### 2. Change Tracking

The `ChangeTracker` records which fields have been modified, allowing repositories to build targeted UPDATE statements.

```go
product.Update(&newName, nil, nil, now)
// product.Changes().Dirty(FieldName) == true
// product.Changes().Dirty(FieldDescription) == false
```

### 3. Domain Events as Intents

Domain events are simple structs captured during aggregate operations. They're enriched with metadata (timestamps, IDs) in the use case layer before being stored in the outbox.

### 4. Repository Returns Mutations

Repositories never apply mutations directly. They return `*spanner.Mutation` objects that are collected into a `Plan` and applied atomically by the use case.

```go
// Repository returns mutation
mut := repo.InsertMut(product)

// Use case collects and applies
plan := committer.NewPlan()
plan.Add(mut)
committer.Apply(ctx, plan)
```

### 5. Transactional Outbox

Events are stored in the `outbox_events` table within the same transaction as aggregate changes, ensuring reliable event delivery without distributed transactions.

## Trade-offs

1. **Custom CommitPlan Implementation**: The requirements reference `github.com/Vektor-AI/commitplan`, which is an internal package not publicly available. We implemented an equivalent `internal/pkg/committer` package that provides the same functionality: collecting Spanner mutations into a plan and applying them atomically.

2. **No background outbox processor**: Events are stored but not published. A separate service would poll the outbox table.

3. **Simplified error handling**: Domain errors are sentinel values. Production systems might use structured error types.

4. **No optimistic locking**: Concurrent updates are handled by Spanner's serializable isolation.

5. **Single aggregate**: The Product aggregate could be split (e.g., separate Pricing aggregate) for larger systems.

## Testing

### Unit Tests
Domain logic is tested in isolation without any infrastructure:
- Money calculations
- Discount validation
- Product state machine transitions
- Business rule enforcement

### E2E Tests
Full integration tests using the Spanner emulator:
- Product creation flow
- Discount application with price calculation
- Business rule validation
- Outbox event verification

## Configuration

| Environment Variable | Default | Description |
|---------------------|---------|-------------|
| `PORT` | `50051` | gRPC server port |
| `SPANNER_PROJECT` | `test-project` | GCP project ID |
| `SPANNER_INSTANCE` | `test-instance` | Spanner instance ID |
| `SPANNER_DATABASE` | `test-database` | Spanner database name |
| `SPANNER_EMULATOR_HOST` | - | Emulator host (required for local dev) |

## License

MIT
