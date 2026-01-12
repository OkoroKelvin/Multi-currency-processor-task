# Multi-Currency Payment Processor - Architecture Document

## Overview

This document describes the architecture and design decisions of the multi-currency payment processing system.

## Design Philosophy

### 1. Financial Safety First

Every design decision prioritizes financial integrity over convenience:

- **Immutable Money Objects**: The `Money` type is immutable - all operations return new instances
- **Double-Entry Bookkeeping**: Every transaction creates balanced debit/credit entries
- **Decimal Precision**: Uses `shopspring/decimal` library, never float64
- **Pessimistic Locking**: Database row locks prevent concurrent balance modifications
- **Idempotency**: Client-generated keys prevent duplicate transactions

### 2. Clean Architecture

The codebase follows a layered architecture with clear separation of concerns:

```
┌─────────────────────────────────────────────────────────────┐
│                      API Layer                              │
│  (HTTP handlers, middleware, DTOs, validation)              │
├─────────────────────────────────────────────────────────────┤
│                    Service Layer                            │
│  (Business logic, transaction orchestration)                │
├─────────────────────────────────────────────────────────────┤
│                   Repository Layer                          │
│  (Data access abstractions, PostgreSQL implementations)     │
├─────────────────────────────────────────────────────────────┤
│                    Domain Layer                             │
│  (Entities, value objects, business rules)                  │
└─────────────────────────────────────────────────────────────┘
```

### 3. Domain-Driven Design

The domain layer contains pure business logic with no external dependencies:

- **Value Objects**: `Money`, `Currency` - immutable, equality by value
- **Entities**: `Account`, `Transaction`, `User` - identity, lifecycle
- **Aggregates**: Account is the aggregate root for balance operations

## Core Components

### Money Value Object

```go
type Money struct {
    amount   decimal.Decimal  // Never float64!
    currency Currency
}
```

Key properties:
- Immutable (all operations return new instances)
- Currency-aware (operations validate currency compatibility)
- Precise (uses decimal library with 4 decimal places internally)

### Double-Entry Bookkeeping

Every financial movement creates exactly two ledger entries:

```
Payment: Alice → Bob ($100 USD)

Ledger Entries:
┌────────────────┬─────────┬────────┬──────────────┐
│ Account        │ Type    │ Amount │ Balance After│
├────────────────┼─────────┼────────┼──────────────┤
│ Alice (Source) │ DEBIT   │ $100   │ $9,900       │
│ Bob (Dest)     │ CREDIT  │ $100   │ $7,600       │
└────────────────┴─────────┴────────┴──────────────┘

Verification: Sum of debits = Sum of credits ✓
```

### Payment Flow

```
┌─────────────────────────────────────────────────────────────────┐
│                    Payment Processing Flow                      │
├─────────────────────────────────────────────────────────────────┤
│                                                                  │
│   1. Check Idempotency Key                                       │
│      ├── Key exists + same hash → Return existing result         │
│      ├── Key exists + different hash → Return 409 Conflict       │
│      └── Key not found → Continue                                │
│                                                                  │
│   2. Validate Request                                            │
│      ├── Parse and validate currency                             │
│      ├── Parse and validate amount                               │
│      └── Validate accounts are different                         │
│                                                                  │
│   3. Begin Database Transaction (SERIALIZABLE isolation)         │
│                                                                  │
│   4. Lock Accounts (SELECT FOR UPDATE)                           │
│      └── Lock in consistent order to prevent deadlocks           │
│                                                                  │
│   5. Validate Account States                                     │
│      ├── Both accounts active                                    │
│      └── Sufficient balance in source                            │
│                                                                  │
│   6. Calculate Exchange Rate (if cross-currency)                 │
│                                                                  │
│   7. Create Transaction Record                                   │
│                                                                  │
│   8. Update Balances                                             │
│      ├── Debit source account                                    │
│      └── Credit destination account                              │
│                                                                  │
│   9. Create Ledger Entries                                       │
│      ├── Debit entry for source                                  │
│      └── Credit entry for destination                            │
│                                                                  │
│  10. Mark Transaction Completed                                  │
│                                                                  │
│  11. Store Idempotency Key                                       │
│                                                                  │
│  12. Commit Transaction                                          │
│                                                                  │
│  13. Return Result                                               │
│                                                                  │
└─────────────────────────────────────────────────────────────────┘
```

### External Payment Flow

External payments differ from internal transfers in key ways:

```
┌─────────────────────────────────────────────────────────────────┐
│              External Payment Processing Flow                   │
├─────────────────────────────────────────────────────────────────┤
│                                                                  │
│   1-6. Same as Internal Payment (idempotency, validation, lock) │
│                                                                  │
│   7. Validate External Account                                   │
│      ├── Destination must have is_external = TRUE                │
│      └── External metadata must be present                       │
│                                                                  │
│   8. Calculate Exchange Rate (if cross-currency)                 │
│                                                                  │
│   9. Create Transaction with External Metadata                   │
│      └── Store: bank_code, account_number, account_name          │
│                                                                  │
│  10. Update Source Balance ONLY                                  │
│      └── External accounts don't track balance                   │
│                                                                  │
│  11. Create Ledger Entries                                       │
│      ├── Debit entry for source (with balance_after)             │
│      └── Credit entry for external (balance_after = 0)           │
│                                                                  │
│  12-13. Complete & Commit (same as internal)                     │
│                                                                  │
└─────────────────────────────────────────────────────────────────┘
```

## Database Design

### Schema Overview

```sql
-- Normalized schema with referential integrity

users (id, email, full_name, status, created_at, updated_at)
   ↓ 1:N
accounts (id, user_id, currency, balance, account_type, is_external, status, version)
   ↓ 1:N                    ↓ 1:N
ledger_entries              transactions
(account_id, entry_type,    (from_account_id, to_account_id, amount, status)
 amount, balance_after)            ↓ 1:N
                            idempotency_keys
                            (key, transaction_id, response)
```

### Account Types

The system supports three account types:

| Type | Purpose | Balance Tracked | User Required |
|------|---------|-----------------|---------------|
| `checking` | Standard user account | ✅ Yes | ✅ Yes |
| `savings` | Interest-bearing account | ✅ Yes | ✅ Yes |
| `external` | Third-party destination | ❌ No | ❌ No |

**External Accounts** store metadata for compliance:
```sql
external_bank_code      VARCHAR(50)   -- e.g., 'CHASE', 'UK-SORT-001'
external_account_number VARCHAR(100)  -- Masked: '****1234'
external_account_name   VARCHAR(255)  -- 'Vendor LLC'
```

### Concurrency Control

**Pessimistic Locking** (Primary):
```sql
SELECT * FROM accounts WHERE id = $1 FOR UPDATE
```

**Optimistic Locking** (Fallback):
```sql
UPDATE accounts SET balance = $1, version = version + 1
WHERE id = $2 AND version = $3
```

## Trade-offs

### Implemented

| Decision | Trade-off |
|----------|-----------|
| SERIALIZABLE isolation | Highest consistency, but lower throughput |
| Pessimistic locking | Prevents races, but can cause lock contention |
| Double-entry bookkeeping | Complete audit trail, but more complex |
| Immutable domain objects | Thread-safe, but more allocations |
| Sync external payments | Simpler code, but not realistic for production |

### Deferred (Would Add With More Time)

| Feature | Why Deferred |
|---------|--------------|
| Authentication | Adds complexity, not core to assessment |
| Real FX provider | Would need external API integration |
| Message queue | Adds infrastructure complexity |
| Distributed tracing | Adds observability infrastructure |
| Rate limiting | Adds middleware complexity |

## Testing Strategy

### Unit Tests ✅ Implemented
- **Domain Layer**: Money operations, entity state machines, transaction lifecycle
- **Service Layer**: Payment processing with mocked dependencies
- **Coverage**: 100% of financial calculations and business logic
- **Test Files**:
  - `tests/unit/money_test.go`
  - `tests/unit/account_test.go`
  - `tests/unit/transaction_test.go`
  - `tests/unit/payment_service_test.go`

### Integration Tests ✅ Implemented
- **Repository Layer**: Against real PostgreSQL (Dockerized)
- **API Layer**: End-to-end scenarios with httptest
- **Concurrency Tests**: Race condition verification under load
- **Test Coverage**:
  - Internal transfers (same & cross-currency)
  - External transfers (same & cross-currency)
  - Idempotency verification
  - Account freeze/unfreeze operations
- **Test Files**:
  - `tests/integration/api_scenarios_test.go` (5 scenarios)
  - `tests/integration/api_test.go` (health & validation)
  - `tests/integration/concurrency_test.go`
  - `tests/integration/repository_test.go`

### Property-Based Tests (Future Enhancement)
- Money arithmetic properties
- Transaction consistency invariants

## Performance Considerations

### Current Implementation
- Connection pooling (25 max connections)
- Prepared statements for common queries
- Pagination on list endpoints

### Production Enhancements
- Read replicas for query scaling
- Redis caching for exchange rates
- Horizontal scaling with sticky sessions
- Database partitioning by account

## Security Considerations

### Implemented
- Non-root Docker user
- Input validation
- SQL injection prevention (parameterized queries)
- Panic recovery middleware

### Would Add
- JWT authentication
- TLS encryption
- API rate limiting
- Audit logging
- Secret management

---

*This architecture document accompanies the codebase and explains the reasoning behind key design decisions.*
