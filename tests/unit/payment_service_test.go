package unit

import (
	"context"
	"database/sql"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/google/uuid"
	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
	"github.com/user/multi-currency-processor/internal/domain"
	"github.com/user/multi-currency-processor/internal/repository"
	"github.com/user/multi-currency-processor/internal/service"
)

type MockAccountRepo struct {
	mock.Mock
}

func (m *MockAccountRepo) Create(ctx context.Context, account *domain.Account) error {
	args := m.Called(ctx, account)
	return args.Error(0)
}

func (m *MockAccountRepo) GetByID(ctx context.Context, id uuid.UUID) (*domain.Account, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*domain.Account), args.Error(1)
}

func (m *MockAccountRepo) GetByIDForUpdate(ctx context.Context, tx *sql.Tx, id uuid.UUID) (*domain.Account, error) {
	args := m.Called(ctx, tx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*domain.Account), args.Error(1)
}

func (m *MockAccountRepo) UpdateWithTx(ctx context.Context, tx *sql.Tx, account *domain.Account) error {
	args := m.Called(ctx, tx, account)
	return args.Error(0)
}

func (m *MockAccountRepo) GetByUserID(ctx context.Context, userID uuid.UUID) ([]*domain.Account, error) {
	args := m.Called(ctx, userID)
	return args.Get(0).([]*domain.Account), args.Error(1)
}

type MockTransactionRepo struct {
	mock.Mock
}

func (m *MockTransactionRepo) Create(ctx context.Context, tx *sql.Tx, txn *domain.Transaction) error {
	args := m.Called(ctx, tx, txn)
	if args.Error(0) == nil {
		txn.ID = uuid.New()
	}
	return args.Error(0)
}

func (m *MockTransactionRepo) Update(ctx context.Context, tx *sql.Tx, txn *domain.Transaction) error {
	args := m.Called(ctx, tx, txn)
	return args.Error(0)
}

func (m *MockTransactionRepo) GetByID(ctx context.Context, id uuid.UUID) (*domain.Transaction, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*domain.Transaction), args.Error(1)
}

func (m *MockTransactionRepo) GetByAccountID(ctx context.Context, accountID uuid.UUID, limit, offset int) ([]*domain.Transaction, error) {
	args := m.Called(ctx, accountID, limit, offset)
	return args.Get(0).([]*domain.Transaction), args.Error(1)
}

type MockLedgerRepo struct {
	mock.Mock
}

func (m *MockLedgerRepo) Create(ctx context.Context, tx *sql.Tx, entry *domain.LedgerEntry) error {
	args := m.Called(ctx, tx, entry)
	return args.Error(0)
}

func (m *MockLedgerRepo) GetByTransactionID(ctx context.Context, transactionID uuid.UUID) ([]*domain.LedgerEntry, error) {
	args := m.Called(ctx, transactionID)
	return args.Get(0).([]*domain.LedgerEntry), args.Error(1)
}

type MockExchangeRateRepo struct {
	mock.Mock
}

func (m *MockExchangeRateRepo) GetRate(ctx context.Context, from, to domain.Currency) (*domain.ExchangeRate, error) {
	args := m.Called(ctx, from, to)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*domain.ExchangeRate), args.Error(1)
}

func (m *MockExchangeRateRepo) UpdateRate(ctx context.Context, rate *domain.ExchangeRate) error {
	args := m.Called(ctx, rate)
	return args.Error(0)
}

type MockIdempotencyRepo struct {
	mock.Mock
}

func (m *MockIdempotencyRepo) Get(ctx context.Context, key string) (*repository.IdempotencyRecord, error) {
	args := m.Called(ctx, key)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*repository.IdempotencyRecord), args.Error(1)
}

func (m *MockIdempotencyRepo) Create(ctx context.Context, tx *sql.Tx, record *repository.IdempotencyRecord) error {
	args := m.Called(ctx, tx, record)
	return args.Error(0)
}

func (m *MockAccountRepo) GetByAccountNumber(ctx context.Context, accountNumber string) (*domain.Account, error) {
	args := m.Called(ctx, accountNumber)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*domain.Account), args.Error(1)
}

func (m *MockAccountRepo) Update(ctx context.Context, account *domain.Account) error {
	args := m.Called(ctx, account)
	return args.Error(0)
}

func (m *MockAccountRepo) List(ctx context.Context, limit, offset int) ([]*domain.Account, error) {
	args := m.Called(ctx, limit, offset)
	return args.Get(0).([]*domain.Account), args.Error(1)
}

func (m *MockTransactionRepo) GetByIdempotencyKey(ctx context.Context, key string) (*domain.Transaction, error) {
	args := m.Called(ctx, key)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*domain.Transaction), args.Error(1)
}

func (m *MockTransactionRepo) List(ctx context.Context, filter repository.TransactionFilter) ([]*domain.Transaction, error) {
	args := m.Called(ctx, filter)
	return args.Get(0).([]*domain.Transaction), args.Error(1)
}

func (m *MockLedgerRepo) GetByAccountID(ctx context.Context, accountID uuid.UUID, limit, offset int) ([]*domain.LedgerEntry, error) {
	args := m.Called(ctx, accountID, limit, offset)
	return args.Get(0).([]*domain.LedgerEntry), args.Error(1)
}

func (m *MockExchangeRateRepo) Create(ctx context.Context, rate *domain.ExchangeRate) error {
	args := m.Called(ctx, rate)
	return args.Error(0)
}

func (m *MockExchangeRateRepo) GetAllRates(ctx context.Context) ([]*domain.ExchangeRate, error) {
	args := m.Called(ctx)
	return args.Get(0).([]*domain.ExchangeRate), args.Error(1)
}

func (m *MockIdempotencyRepo) DeleteExpired(ctx context.Context) (int64, error) {
	args := m.Called(ctx)
	return args.Get(0).(int64), args.Error(1)
}

func TestPaymentService_ProcessInternalPayment(t *testing.T) {
	db, mockDB, err := sqlmock.New()
	require.NoError(t, err)
	defer db.Close()

	mockAccountRepo := new(MockAccountRepo)
	mockTxnRepo := new(MockTransactionRepo)
	mockLedgerRepo := new(MockLedgerRepo)
	mockRateRepo := new(MockExchangeRateRepo)
	mockIdempRepo := new(MockIdempotencyRepo)

	idempotencyService := service.NewIdempotencyService(mockIdempRepo, time.Hour)
	paymentService := service.NewPaymentService(db, mockAccountRepo, mockTxnRepo, mockLedgerRepo, mockRateRepo, idempotencyService)

	ctx := context.Background()
	fromID := uuid.New()
	toID := uuid.New()
	idempotencyKey := "test-key"

	req := service.InternalPaymentRequest{
		FromAccountID:  fromID,
		ToAccountID:    toID,
		Amount:         "100.00",
		Currency:       "USD",
		IdempotencyKey: idempotencyKey,
		Reference:      "ref",
		Description:    "desc",
	}

	t.Run("success same currency", func(t *testing.T) {

		mockIdempRepo.On("Get", ctx, idempotencyKey).Return(nil, nil)

		mockDB.ExpectBegin()

		fromAccount := &domain.Account{
			ID: fromID, Currency: domain.CurrencyUSD, Status: domain.AccountStatusActive,
			Balance: mustParseMoney("1000.00", domain.CurrencyUSD),
		}
		toAccount := &domain.Account{
			ID: toID, Currency: domain.CurrencyUSD, Status: domain.AccountStatusActive,
			Balance: mustParseMoney("50.00", domain.CurrencyUSD),
		}

		mockAccountRepo.On("GetByIDForUpdate", ctx, mock.Anything, fromID).Return(fromAccount, nil)
		mockAccountRepo.On("GetByIDForUpdate", ctx, mock.Anything, toID).Return(toAccount, nil)

		mockTxnRepo.On("Create", ctx, mock.Anything, mock.AnythingOfType("*domain.Transaction")).Return(nil).Run(func(args mock.Arguments) {
			txn := args.Get(2).(*domain.Transaction)
			assert.Equal(t, "100", txn.Amount.Amount().String())
			assert.Equal(t, "USD", txn.Currency.String())
		})

		mockAccountRepo.On("UpdateWithTx", ctx, mock.Anything, mock.MatchedBy(func(a *domain.Account) bool {
			return a.ID == fromID
		})).Return(nil).Run(func(args mock.Arguments) {
			acc := args.Get(2).(*domain.Account)
			assert.Equal(t, "900", acc.Balance.Amount().String())
		})

		mockAccountRepo.On("UpdateWithTx", ctx, mock.Anything, mock.MatchedBy(func(a *domain.Account) bool {
			return a.ID == toID
		})).Return(nil).Run(func(args mock.Arguments) {
			acc := args.Get(2).(*domain.Account)
			assert.Equal(t, "150", acc.Balance.Amount().String())
		})

		mockLedgerRepo.On("Create", ctx, mock.Anything, mock.Anything).Return(nil).Times(2)

		mockTxnRepo.On("Update", ctx, mock.Anything, mock.Anything).Return(nil)

		mockIdempRepo.On("Create", ctx, mock.Anything, mock.Anything).Return(nil)

		mockDB.ExpectCommit()

		result, err := paymentService.ProcessInternalPayment(ctx, req)
		require.NoError(t, err)
		assert.NotNil(t, result)
		assert.False(t, result.IsIdempotent)
		assert.Equal(t, domain.TransactionStatusCompleted, result.Transaction.Status)

		mockAccountRepo.AssertExpectations(t)
		mockTxnRepo.AssertExpectations(t)
		mockDB.ExpectationsWereMet()
	})

	t.Run("success cross currency", func(t *testing.T) {
		db2, mockDB2, err := sqlmock.New()
		require.NoError(t, err)
		defer db2.Close()

		mockAccountRepo2 := new(MockAccountRepo)
		mockTxnRepo2 := new(MockTransactionRepo)
		mockLedgerRepo2 := new(MockLedgerRepo)
		mockRateRepo2 := new(MockExchangeRateRepo)
		mockIdempRepo2 := new(MockIdempotencyRepo)

		idempService2 := service.NewIdempotencyService(mockIdempRepo2, time.Hour)
		svc2 := service.NewPaymentService(db2, mockAccountRepo2, mockTxnRepo2, mockLedgerRepo2, mockRateRepo2, idempService2)

		reqCross := req
		reqCross.IdempotencyKey = "int-cross-key"

		mockIdempRepo2.On("Get", ctx, reqCross.IdempotencyKey).Return(nil, nil)
		mockDB2.ExpectBegin()

		fromAccount := &domain.Account{
			ID: fromID, Currency: domain.CurrencyUSD, Status: domain.AccountStatusActive,
			Balance: mustParseMoney("1000.00", domain.CurrencyUSD),
		}
		toAccount := &domain.Account{
			ID: toID, Currency: domain.CurrencyEUR, Status: domain.AccountStatusActive,
			Balance: mustParseMoney("50.00", domain.CurrencyEUR),
		}

		mockAccountRepo2.On("GetByIDForUpdate", ctx, mock.Anything, fromID).Return(fromAccount, nil)
		mockAccountRepo2.On("GetByIDForUpdate", ctx, mock.Anything, toID).Return(toAccount, nil)

		rate := &domain.ExchangeRate{
			FromCurrency: domain.CurrencyUSD,
			ToCurrency:   domain.CurrencyEUR,
			Rate:         decimal.NewFromFloat(0.92),
		}
		mockRateRepo2.On("GetRate", ctx, domain.CurrencyUSD, domain.CurrencyEUR).Return(rate, nil)

		mockTxnRepo2.On("Create", ctx, mock.Anything, mock.AnythingOfType("*domain.Transaction")).Return(nil).Run(func(args mock.Arguments) {
			txn := args.Get(2).(*domain.Transaction)
			assert.Equal(t, "100", txn.Amount.Amount().String())
			assert.Equal(t, "92", txn.ConvertedAmount.Amount().String())
		})

		mockAccountRepo2.On("UpdateWithTx", ctx, mock.Anything, mock.Anything).Return(nil).Times(2)

		mockLedgerRepo2.On("Create", ctx, mock.Anything, mock.Anything).Return(nil).Times(2)

		mockTxnRepo2.On("Update", ctx, mock.Anything, mock.Anything).Return(nil)

		mockIdempRepo2.On("Create", ctx, mock.Anything, mock.Anything).Return(nil)

		mockDB2.ExpectCommit()

		result, err := svc2.ProcessInternalPayment(ctx, reqCross)
		require.NoError(t, err)
		assert.NotNil(t, result)
		assert.Equal(t, "92", result.Transaction.ConvertedAmount.Amount().String())

		mockDB2.ExpectationsWereMet()
	})
}

func mustParseMoney(amount string, currency domain.Currency) domain.Money {
	m, _ := domain.NewMoneyFromString(amount, currency)
	return m
}

func TestPaymentService_ProcessExternalPayment(t *testing.T) {
	db, mockDB, err := sqlmock.New()
	require.NoError(t, err)
	defer db.Close()

	mockAccountRepo := new(MockAccountRepo)
	mockTxnRepo := new(MockTransactionRepo)
	mockLedgerRepo := new(MockLedgerRepo)
	mockRateRepo := new(MockExchangeRateRepo)
	mockIdempRepo := new(MockIdempotencyRepo)

	idempotencyService := service.NewIdempotencyService(mockIdempRepo, time.Hour)
	paymentService := service.NewPaymentService(db, mockAccountRepo, mockTxnRepo, mockLedgerRepo, mockRateRepo, idempotencyService)

	ctx := context.Background()
	fromID := uuid.New()
	toID := uuid.New()
	idempotencyKey := "ext-test-key"

	req := service.ExternalPaymentRequest{
		FromAccountID:  fromID,
		ToAccountID:    toID,
		Amount:         "100.00",
		Currency:       "USD",
		IdempotencyKey: idempotencyKey,
		Reference:      "ref-ext",
		Description:    "desc-ext",
	}

	t.Run("success same currency", func(t *testing.T) {
		mockIdempRepo.On("Get", ctx, idempotencyKey).Return(nil, nil)

		mockDB.ExpectBegin()

		fromAccount := &domain.Account{
			ID: fromID, Currency: domain.CurrencyUSD, Status: domain.AccountStatusActive,
			Balance: mustParseMoney("1000.00", domain.CurrencyUSD),
		}
		toAccount := &domain.Account{
			ID: toID, Currency: domain.CurrencyUSD, Status: domain.AccountStatusActive,
			IsExternal: true,
		}

		mockAccountRepo.On("GetByIDForUpdate", ctx, mock.Anything, fromID).Return(fromAccount, nil)

		mockAccountRepo.On("GetByID", ctx, toID).Return(toAccount, nil)

		mockTxnRepo.On("Create", ctx, mock.Anything, mock.AnythingOfType("*domain.Transaction")).Return(nil).Run(func(args mock.Arguments) {
			txn := args.Get(2).(*domain.Transaction)
			assert.Equal(t, domain.TransactionTypeExternalTransfer, txn.TransactionType)
			assert.Equal(t, "100", txn.Amount.Amount().String())
		})

		mockAccountRepo.On("UpdateWithTx", ctx, mock.Anything, mock.MatchedBy(func(a *domain.Account) bool {
			return a.ID == fromID
		})).Return(nil).Run(func(args mock.Arguments) {
			acc := args.Get(2).(*domain.Account)
			assert.Equal(t, "900", acc.Balance.Amount().String())
		})

		mockLedgerRepo.On("Create", ctx, mock.Anything, mock.Anything).Return(nil).Times(2)

		mockTxnRepo.On("Update", ctx, mock.Anything, mock.Anything).Return(nil)

		mockIdempRepo.On("Create", ctx, mock.Anything, mock.Anything).Return(nil)

		mockDB.ExpectCommit()

		result, err := paymentService.ProcessExternalPayment(ctx, req)
		require.NoError(t, err)
		assert.NotNil(t, result)
		assert.Equal(t, domain.TransactionStatusCompleted, result.Transaction.Status)

		mockAccountRepo.AssertExpectations(t)
		mockTxnRepo.AssertExpectations(t)
		mockDB.ExpectationsWereMet()
	})

	t.Run("success cross currency", func(t *testing.T) {
		db2, mockDB2, err := sqlmock.New()
		require.NoError(t, err)
		defer db2.Close()

		mockAccountRepo2 := new(MockAccountRepo)
		mockTxnRepo2 := new(MockTransactionRepo)
		mockLedgerRepo2 := new(MockLedgerRepo)
		mockRateRepo2 := new(MockExchangeRateRepo)
		mockIdempRepo2 := new(MockIdempotencyRepo)

		idempService2 := service.NewIdempotencyService(mockIdempRepo2, time.Hour)
		svc2 := service.NewPaymentService(db2, mockAccountRepo2, mockTxnRepo2, mockLedgerRepo2, mockRateRepo2, idempService2)

		reqCross := req
		reqCross.IdempotencyKey = "ext-cross-key"

		mockIdempRepo2.On("Get", ctx, reqCross.IdempotencyKey).Return(nil, nil)
		mockDB2.ExpectBegin()

		fromAccount := &domain.Account{
			ID: fromID, Currency: domain.CurrencyUSD, Status: domain.AccountStatusActive,
			Balance: mustParseMoney("1000.00", domain.CurrencyUSD),
		}
		toAccount := &domain.Account{
			ID: toID, Currency: domain.CurrencyGBP, Status: domain.AccountStatusActive,
			IsExternal: true,
		}

		mockAccountRepo2.On("GetByIDForUpdate", ctx, mock.Anything, fromID).Return(fromAccount, nil)
		mockAccountRepo2.On("GetByID", ctx, toID).Return(toAccount, nil)

		rate := &domain.ExchangeRate{
			FromCurrency: domain.CurrencyUSD,
			ToCurrency:   domain.CurrencyGBP,
			Rate:         decimal.NewFromFloat(0.75),
		}
		mockRateRepo2.On("GetRate", ctx, domain.CurrencyUSD, domain.CurrencyGBP).Return(rate, nil)

		mockTxnRepo2.On("Create", ctx, mock.Anything, mock.AnythingOfType("*domain.Transaction")).Return(nil).Run(func(args mock.Arguments) {
			txn := args.Get(2).(*domain.Transaction)
			assert.Equal(t, "100", txn.Amount.Amount().String())         // Source Amount
			assert.Equal(t, "75", txn.ConvertedAmount.Amount().String()) // Converted Amount (100 * 0.75)
		})

		mockAccountRepo2.On("UpdateWithTx", ctx, mock.Anything, mock.Anything).Return(nil)

		mockLedgerRepo2.On("Create", ctx, mock.Anything, mock.Anything).Return(nil).Times(2)

		mockTxnRepo2.On("Update", ctx, mock.Anything, mock.Anything).Return(nil)

		mockIdempRepo2.On("Create", ctx, mock.Anything, mock.Anything).Return(nil)

		mockDB2.ExpectCommit()

		result, err := svc2.ProcessExternalPayment(ctx, reqCross)
		require.NoError(t, err)
		assert.NotNil(t, result)
		assert.Equal(t, "75", result.Transaction.ConvertedAmount.Amount().String())

		mockDB2.ExpectationsWereMet()
	})
}
