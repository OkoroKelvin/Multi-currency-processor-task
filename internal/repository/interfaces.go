package repository

import (
	"context"
	"database/sql"
	"time"

	"github.com/google/uuid"

	"github.com/user/multi-currency-processor/internal/domain"
)

type Tx = *sql.Tx

type AccountRepository interface {
	Create(ctx context.Context, account *domain.Account) error
	GetByID(ctx context.Context, id uuid.UUID) (*domain.Account, error)
	GetByIDForUpdate(ctx context.Context, tx *sql.Tx, id uuid.UUID) (*domain.Account, error)
	GetByUserID(ctx context.Context, userID uuid.UUID) ([]*domain.Account, error)
	GetByAccountNumber(ctx context.Context, accountNumber string) (*domain.Account, error)
	Update(ctx context.Context, account *domain.Account) error
	UpdateWithTx(ctx context.Context, tx *sql.Tx, account *domain.Account) error
	List(ctx context.Context, limit, offset int) ([]*domain.Account, error)
}

type TransactionRepository interface {
	Create(ctx context.Context, tx *sql.Tx, transaction *domain.Transaction) error
	GetByID(ctx context.Context, id uuid.UUID) (*domain.Transaction, error)
	GetByIdempotencyKey(ctx context.Context, key string) (*domain.Transaction, error)
	Update(ctx context.Context, tx *sql.Tx, transaction *domain.Transaction) error
	GetByAccountID(ctx context.Context, accountID uuid.UUID, limit, offset int) ([]*domain.Transaction, error)
	List(ctx context.Context, filter TransactionFilter) ([]*domain.Transaction, error)
}

type TransactionFilter struct {
	AccountID       *uuid.UUID
	Status          *domain.TransactionStatus
	TransactionType *domain.TransactionType
	FromDate        *time.Time
	ToDate          *time.Time
	Limit           int
	Offset          int
}

type LedgerRepository interface {
	Create(ctx context.Context, tx *sql.Tx, entry *domain.LedgerEntry) error
	GetByTransactionID(ctx context.Context, transactionID uuid.UUID) ([]*domain.LedgerEntry, error)
	GetByAccountID(ctx context.Context, accountID uuid.UUID, limit, offset int) ([]*domain.LedgerEntry, error)
}

type UserRepository interface {
	Create(ctx context.Context, user *domain.User) error
	GetByID(ctx context.Context, id uuid.UUID) (*domain.User, error)
	GetByEmail(ctx context.Context, email string) (*domain.User, error)
	Update(ctx context.Context, user *domain.User) error
	List(ctx context.Context, limit, offset int) ([]*domain.User, error)
}

type ExchangeRateRepository interface {
	GetRate(ctx context.Context, from, to domain.Currency) (*domain.ExchangeRate, error)
	GetAllRates(ctx context.Context) ([]*domain.ExchangeRate, error)
	Create(ctx context.Context, rate *domain.ExchangeRate) error
}

type IdempotencyRepository interface {
	Get(ctx context.Context, key string) (*IdempotencyRecord, error)
	Create(ctx context.Context, tx *sql.Tx, record *IdempotencyRecord) error
	DeleteExpired(ctx context.Context) (int64, error)
}

type IdempotencyRecord struct {
	Key            string
	TransactionID  uuid.UUID
	RequestHash    string
	ResponseStatus int
	ResponseBody   []byte
	CreatedAt      time.Time
	ExpiresAt      time.Time
}
