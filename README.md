# Multi-Currency Payment Processing System

A production-ready multi-currency payment processing system built with Go and PostgreSQL, implementing **double-entry bookkeeping** for financial integrity.

## 🚀 Quick Start

```bash
# Start everything with Docker Compose
docker-compose up --build

# The API will be available at http://localhost:8080
```

**If you see empty data** (e.g., `/api/v1/accounts/` returns `[]`), restart with a fresh database:

```bash
docker-compose down
docker volume rm multi-currency-processor_postgres_data
docker-compose up -d
```

## 📋 Features

### Core Functionality
- ✅ **Internal Payments** - Transfer between users in USD, EUR, GBP
- ✅ **External Payments** - Transfer to external bank accounts
- ✅ **Multi-Currency Support** - Automatic currency conversion with exchange rates
- ✅ **Double-Entry Bookkeeping** - Every transaction creates balanced ledger entries

### Production-Ready Features
- ✅ **Idempotency** - Client-generated keys prevent duplicate payments
- ✅ **Decimal Precision** - Uses `shopspring/decimal` (not float64) for financial accuracy
- ✅ **Pessimistic Locking** - `SELECT FOR UPDATE` prevents race conditions
- ✅ **Optimistic Locking** - Version-based concurrency control
- ✅ **Audit Trail** - Immutable transaction and ledger records
- ✅ **Structured Logging** - JSON logs with request IDs
- ✅ **Health Checks** - Liveness and readiness endpoints for Kubernetes
- ✅ **Graceful Shutdown** - Proper connection draining
- ✅ **Input Validation** - Request validation with detailed error messages

## 🏗️ Architecture

```
cmd/
└── server/
    └── main.go                 # Application entry point

internal/
├── config/                     # Configuration management
├── domain/                     # Core business entities (immutable)
│   ├── money.go               # Money value object
│   ├── currency.go            # Currency type
│   ├── account.go             # Account entity
│   ├── transaction.go         # Transaction & LedgerEntry
│   └── exchange_rate.go       # Exchange rate entity
├── repository/                 # Data access layer
│   ├── interfaces.go          # Repository interfaces
│   └── postgres/              # PostgreSQL implementations
├── service/                    # Business logic layer
│   ├── payment.go             # Payment processing
│   ├── currency.go            # Currency conversion
│   └── account.go             # Account management
├── api/                        # HTTP API layer
│   ├── handler/               # Request handlers
│   ├── middleware/            # HTTP middleware
│   ├── dto/                   # Request/Response DTOs
│   └── router.go              # Route configuration
└── database/
    ├── postgres.go            # Database connection
    └── migrations/            # SQL migrations
```

## 📡 API Endpoints

### Payments

| Method | Endpoint | Description |
|--------|----------|-------------|
| `POST` | `/api/v1/payments/internal` | Process payment between internal users |
| `POST` | `/api/v1/payments/external` | Process payment to external account |
| `GET` | `/api/v1/payments/{id}` | Get payment details |
| `GET` | `/api/v1/payments/{id}/ledger` | Get ledger entries for payment |

### Accounts

| Method | Endpoint | Description |
|--------|----------|-------------|
| `GET` | `/api/v1/accounts` | List all accounts |
| `POST` | `/api/v1/accounts` | Create internal account |
| `POST` | `/api/v1/accounts/external` | Create external account |
| `GET` | `/api/v1/accounts/{id}` | Get account details |
| `GET` | `/api/v1/accounts/{id}/balance` | Get account balance |
| `GET` | `/api/v1/accounts/{id}/transactions` | Get account transactions |
| `GET` | `/api/v1/accounts/{id}/ledger` | Get account ledger entries |
| `POST` | `/api/v1/accounts/{id}/freeze` | Freeze account |
| `POST` | `/api/v1/accounts/{id}/unfreeze` | Unfreeze account |

### Reference Data

| Method | Endpoint | Description |
|--------|----------|-------------|
| `GET` | `/api/v1/exchange-rates` | Get current exchange rates |
| `GET` | `/api/v1/currencies` | Get supported currencies |

### Health Checks

| Method | Endpoint | Description |
|--------|----------|-------------|
| `GET` | `/health/live` | Liveness probe |
| `GET` | `/health/ready` | Readiness probe (checks DB) |

## 🔧 API Usage Examples

### Process Internal Payment

```bash
curl -X POST http://localhost:8080/api/v1/payments/internal \
  -H "Content-Type: application/json" \
  -d '{
    "idempotency_key": "unique-key-123",
    "from_account_id": "d0eebc99-9c0b-4ef8-bb6d-6bb9bd380a44",
    "to_account_id": "e0eebc99-9c0b-4ef8-bb6d-6bb9bd380a55",
    "amount": "100.00",
    "currency": "USD",
    "reference": "Invoice #123",
    "description": "Payment for services"
  }'
```

### Process Cross-Currency Payment (USD → GBP)

```bash
curl -X POST http://localhost:8080/api/v1/payments/internal \
  -H "Content-Type: application/json" \
  -d '{
    "idempotency_key": "cross-currency-456",
    "from_account_id": "d0eebc99-9c0b-4ef8-bb6d-6bb9bd380a44",
    "to_account_id": "e1eebc99-9c0b-4ef8-bb6d-6bb9bd380a56",
    "amount": "100.00",
    "currency": "USD",
    "reference": "Cross-currency transfer"
  }'
```

### Process External Payment

```bash
curl -X POST http://localhost:8080/api/v1/payments/external \
  -H "Content-Type: application/json" \
  -d '{
    "idempotency_key": "external-789",
    "from_account_id": "d0eebc99-9c0b-4ef8-bb6d-6bb9bd380a44",
    "to_account_id": "f1eebc99-9c0b-4ef8-bb6d-6bb9bd380a67",
    "amount": "500.00",
    "currency": "USD",
    "reference": "Vendor payment"
  }'
```

### Get Account Balance

```bash
curl http://localhost:8080/api/v1/accounts/d0eebc99-9c0b-4ef8-bb6d-6bb9bd380a44/balance
```

### Get Ledger Entries

```bash
curl http://localhost:8080/api/v1/accounts/d0eebc99-9c0b-4ef8-bb6d-6bb9bd380a44/ledger
```

## 🧪 Testing

The system has comprehensive test coverage across unit and integration tests.

### Unit Tests

Unit tests cover domain logic, business rules, and service layer with mocked dependencies.

```bash
# Run all unit tests
go test -v ./tests/unit

# Run with coverage
go test -coverprofile coverage.out ./tests/unit
go tool cover -html coverage.out
```

**What's Tested:**
- ✅ Money arithmetic and currency operations
- ✅ Account state transitions (freeze, unfreeze, close)
- ✅ Transaction lifecycle and validation
- ✅ Payment service logic (internal & external transfers)

### Integration Tests

Integration tests verify end-to-end functionality against a real PostgreSQL database.

**Prerequisites:**
```bash
# Start the test database
docker-compose up -d postgres
```

**Run Integration Tests:**
```powershell
# PowerShell (Windows)
$env:TEST_DB_DSN='postgres://payments:payments_secret@localhost:54329/payments_db?sslmode=disable'
go test -v ./tests/integration

# Bash (Linux/Mac)
export TEST_DB_DSN='postgres://payments:payments_secret@localhost:54329/payments_db?sslmode=disable'
go test -v ./tests/integration
```

**What's Tested:**
- ✅ **API Scenarios** (5 end-to-end flows):
  - Internal transfer (same currency)
  - Internal transfer (cross-currency: USD → EUR)
  - External transfer (same currency)
  - Idempotency verification
  - External transfer (cross-currency: USD → GBP)
- ✅ **Concurrency Safety**: Race condition prevention under load
- ✅ **Repository Layer**: Database operations and constraints
- ✅ **Health Checks**: Liveness and readiness endpoints

### Run All Tests

```bash
# Run everything (unit + integration)
$env:TEST_DB_DSN='postgres://payments:payments_secret@localhost:54329/payments_db?sslmode=disable'
go test -v ./...

# With race detector
go test -race -v ./...
```

### Test Coverage Summary

| Test Suite | Files | Coverage |
|------------|-------|----------|
| Unit Tests | 4 files | Domain & Service layers |
| Integration Tests | 4 files | API, Repository, Concurrency |
| **Total** | **8 test files** | **All core requirements** |

## 🔒 Financial Integrity

### Double-Entry Bookkeeping

Every payment creates **two ledger entries**:
1. **Debit** on the source account (money going out)
2. **Credit** on the destination account (money coming in)

This ensures the accounting equation always balances.

### Example Ledger for $100 USD Transfer

| Entry | Account | Type | Amount | Balance After |
|-------|---------|------|--------|---------------|
| 1 | Alice (USD) | DEBIT | $100.00 | $9,900.00 |
| 2 | Bob (USD) | CREDIT | $100.00 | $7,600.00 |

### Idempotency

The `idempotency_key` field prevents duplicate payments:
- First request: Payment is processed, key is stored
- Duplicate request (same key): Original result is returned
- Same key, different parameters: Error (409 Conflict)

### Race Condition Prevention

```
Transaction 1                   Transaction 2
     |                               |
     v                               v
BEGIN TX                        BEGIN TX
     |                               |
     v                               |
SELECT ... FOR UPDATE               |
(locks row)                         |
     |                               v
UPDATE balance                  SELECT ... FOR UPDATE
     |                          (waits for lock)
     v                               |
COMMIT                               |
     |                               v
     |                          (now gets lock)
     v                               v
(done)                          continues...
```

## 📊 Test Accounts

The system is seeded with test data for demonstration:

### Users
| ID | Email | Name |
|----|-------|------|
| `a0eebc99-9c0b-4ef8-bb6d-6bb9bd380a11` | alice@example.com | Alice Johnson |
| `b0eebc99-9c0b-4ef8-bb6d-6bb9bd380a22` | bob@example.com | Bob Smith |
| `c0eebc99-9c0b-4ef8-bb6d-6bb9bd380a33` | charlie@example.com | Charlie Brown |

### Accounts
| ID | User | Currency | Initial Balance |
|----|------|----------|-----------------|
| `d0eebc99-9c0b-4ef8-bb6d-6bb9bd380a44` | Alice | USD | $10,000 |
| `d1eebc99-9c0b-4ef8-bb6d-6bb9bd380a45` | Alice | EUR | €5,000 |
| `e0eebc99-9c0b-4ef8-bb6d-6bb9bd380a55` | Bob | USD | $7,500 |
| `e1eebc99-9c0b-4ef8-bb6d-6bb9bd380a56` | Bob | GBP | £3,000 |
| `f0eebc99-9c0b-4ef8-bb6d-6bb9bd380a66` | Charlie | EUR | €8,000 |
| `f1eebc99-9c0b-4ef8-bb6d-6bb9bd380a67` | External | USD | $0 (External) |

### Exchange Rates
| From | To | Rate |
|------|-----|------|
| USD | EUR | 0.9215 |
| USD | GBP | 0.7923 |
| EUR | USD | 1.0852 |
| EUR | GBP | 0.8601 |
| GBP | USD | 1.2621 |
| GBP | EUR | 1.1627 |

## 🛠️ Development

### Prerequisites
- Go 1.21+
- Docker & Docker Compose
- Make (optional)

### Local Development

```bash
# Start PostgreSQL only
docker-compose up postgres

# Run the application locally
export DATABASE_URL="postgres://payments:payments_secret@localhost:5432/payments_db?sslmode=disable"
go run ./cmd/server

# Or with Make
make dev
```

### Project Structure

```
├── cmd/server/          # Application entry point
├── internal/            # Private application code
├── pkg/                 # Public libraries
├── docker-compose.yml   # Docker orchestration
├── Dockerfile           # Container build
├── Makefile            # Development commands
└── README.md           # This file
```

## 🚀 What Would Be Added With More Time

### High Priority
1. **Authentication & Authorization** - JWT tokens, RBAC
2. **Real FX Integration** - Connect to live exchange rate providers
3. **Payment Rails** - SWIFT/SEPA/ACH for external payments
4. **Event Sourcing** - Store all state changes as events
5. **Retry Queue** - Failed external payments retry with backoff

### Medium Priority
6. **Distributed Tracing** - OpenTelemetry integration
7. **Metrics** - Prometheus metrics for monitoring
8. **API Rate Limiting** - Per-user/per-IP rate limits
9. **Webhook Notifications** - Notify clients of status changes
10. **Batch Processing** - Bulk payment files

### Nice to Have
11. **Multi-tenancy** - Isolate data by organization
12. **Compliance Checks** - AML/KYC integration points
13. **Scheduled Payments** - Future-dated transactions
14. **Admin Dashboard** - Internal operations tools

## 📄 License

MIT License

---

Built with ❤️ By Kelvin Okoro email: okorokelvinemoakpo@yahoo.com#   M u l t i - c u r r e n c y - p r o c e s s o r - t a s k  
 