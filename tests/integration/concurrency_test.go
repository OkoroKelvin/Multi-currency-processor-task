package integration

import (
	"context"
	"database/sql"
	"os"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/google/uuid"
	_ "github.com/lib/pq"
	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/user/multi-currency-processor/internal/domain"
	"github.com/user/multi-currency-processor/internal/repository/postgres"
	"github.com/user/multi-currency-processor/internal/service"
)

func TestConcurrencyTransfer(t *testing.T) {
	dsn := os.Getenv(testDBDSNEnvVar)
	if dsn == "" {
		t.Skip(testDBDSNNotSetMsg)
	}

	db, err := sql.Open("postgres", dsn)
	require.NoError(t, err)
	defer db.Close()

	_, err = db.Exec("TRUNCATE TABLE accounts, users, transactions, ledger_entries, idempotency_keys CASCADE")
	require.NoError(t, err)

	accountRepo := postgres.NewAccountRepository(db)
	userRepo := postgres.NewUserRepository(db)
	ledgerRepo := postgres.NewLedgerRepository(db)
	txRepo := postgres.NewTransactionRepository(db)
	rateRepo := postgres.NewExchangeRateRepository(db)
	idempotencyRepo := postgres.NewIdempotencyRepository(db)

	idempotencyService := service.NewIdempotencyService(idempotencyRepo, time.Hour)
	paymentService := service.NewPaymentService(db, accountRepo, txRepo, ledgerRepo, rateRepo, idempotencyService)

	ctx := context.Background()

	user := domain.NewUser("concurrent@test.com", "Concurrent User")
	require.NoError(t, userRepo.Create(ctx, user))

	balance1000, _ := domain.NewMoneyFromString("1000.00", domain.CurrencyUSD)
	acc1 := &domain.Account{
		ID:            uuid.New(),
		UserID:        &user.ID,
		AccountNumber: "CONCURRENT-A1",
		Currency:      domain.CurrencyUSD,
		Balance:       balance1000,
		AccountType:   domain.AccountTypeChecking,
		Status:        domain.AccountStatusActive,
		Version:       1,
		CreatedAt:     time.Now(),
		UpdatedAt:     time.Now(),
	}
	require.NoError(t, accountRepo.Create(ctx, acc1))

	balance0, _ := domain.NewMoneyFromString("0.00", domain.CurrencyUSD)
	acc2 := &domain.Account{
		ID:            uuid.New(),
		UserID:        &user.ID,
		AccountNumber: "CONCURRENT-A2",
		Currency:      domain.CurrencyUSD,
		Balance:       balance0,
		AccountType:   domain.AccountTypeChecking,
		Status:        domain.AccountStatusActive,
		Version:       1,
		CreatedAt:     time.Now(),
		UpdatedAt:     time.Now(),
	}
	require.NoError(t, accountRepo.Create(ctx, acc2))

	rate := &domain.ExchangeRate{
		ID:           uuid.New(),
		FromCurrency: domain.CurrencyUSD,
		ToCurrency:   domain.CurrencyUSD,
		Rate:         decimal.NewFromInt(1),
		EffectiveAt:  time.Now(),
		Source:       "test",
	}
	require.NoError(t, rateRepo.Create(ctx, rate))

	workers := 10
	amountPerTransfer := "10"
	var successCount int32
	var errorCount int32
	var wg sync.WaitGroup

	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			req := service.InternalPaymentRequest{
				IdempotencyKey: uuid.New().String(),
				FromAccountID:  acc1.ID,
				ToAccountID:    acc2.ID,
				Amount:         amountPerTransfer,
				Currency:       "USD",
				Reference:      "CONCURRENT-TEST",
				Description:    "Concurrent transfer test",
			}

			_, err := paymentService.ProcessInternalPayment(context.Background(), req)
			if err != nil {
				atomic.AddInt32(&errorCount, 1)
				t.Logf("Worker %d error: %v", idx, err)
			} else {
				atomic.AddInt32(&successCount, 1)
			}
		}(i)
	}

	wg.Wait()

	t.Logf("Success: %d, Errors: %d", successCount, errorCount)

	updatedAcc1, err := accountRepo.GetByID(ctx, acc1.ID)
	require.NoError(t, err)

	updatedAcc2, err := accountRepo.GetByID(ctx, acc2.ID)
	require.NoError(t, err)

	expectedAcc1Balance := decimal.NewFromInt(1000).Sub(decimal.NewFromInt(int64(successCount) * 10))
	expectedAcc2Balance := decimal.NewFromInt(int64(successCount) * 10)

	actualAcc1Balance := updatedAcc1.Balance.Amount()
	actualAcc2Balance := updatedAcc2.Balance.Amount()

	t.Logf("Account 1 balance: %s (expected: %s)", actualAcc1Balance.String(), expectedAcc1Balance.String())
	t.Logf("Account 2 balance: %s (expected: %s)", actualAcc2Balance.String(), expectedAcc2Balance.String())

	totalBefore := decimal.NewFromInt(1000)
	totalAfter := actualAcc1Balance.Add(actualAcc2Balance)
	assert.True(t, totalBefore.Equal(totalAfter), "Money conservation violated: before=%s, after=%s", totalBefore.String(), totalAfter.String())
}

func TestConcurrencyIdempotency(t *testing.T) {
	dsn := os.Getenv(testDBDSNEnvVar)
	if dsn == "" {
		t.Skip(testDBDSNNotSetMsg)
	}

	db, err := sql.Open("postgres", dsn)
	require.NoError(t, err)
	defer db.Close()

	_, err = db.Exec("TRUNCATE TABLE accounts, users, transactions, ledger_entries, idempotency_keys CASCADE")
	require.NoError(t, err)

	accountRepo := postgres.NewAccountRepository(db)
	userRepo := postgres.NewUserRepository(db)
	ledgerRepo := postgres.NewLedgerRepository(db)
	txRepo := postgres.NewTransactionRepository(db)
	rateRepo := postgres.NewExchangeRateRepository(db)
	idempotencyRepo := postgres.NewIdempotencyRepository(db)

	idempotencyService := service.NewIdempotencyService(idempotencyRepo, time.Hour)
	paymentService := service.NewPaymentService(db, accountRepo, txRepo, ledgerRepo, rateRepo, idempotencyService)

	ctx := context.Background()

	user := domain.NewUser("idemp@test.com", "Idempotency User")
	require.NoError(t, userRepo.Create(ctx, user))

	balance1000, _ := domain.NewMoneyFromString("1000.00", domain.CurrencyUSD)
	acc1 := &domain.Account{
		ID:            uuid.New(),
		UserID:        &user.ID,
		AccountNumber: "IDEMP-A1",
		Currency:      domain.CurrencyUSD,
		Balance:       balance1000,
		AccountType:   domain.AccountTypeChecking,
		Status:        domain.AccountStatusActive,
		Version:       1,
		CreatedAt:     time.Now(),
		UpdatedAt:     time.Now(),
	}
	require.NoError(t, accountRepo.Create(ctx, acc1))

	balance0, _ := domain.NewMoneyFromString("0.00", domain.CurrencyUSD)
	acc2 := &domain.Account{
		ID:            uuid.New(),
		UserID:        &user.ID,
		AccountNumber: "IDEMP-A2",
		Currency:      domain.CurrencyUSD,
		Balance:       balance0,
		AccountType:   domain.AccountTypeChecking,
		Status:        domain.AccountStatusActive,
		Version:       1,
		CreatedAt:     time.Now(),
		UpdatedAt:     time.Now(),
	}
	require.NoError(t, accountRepo.Create(ctx, acc2))

	rate := &domain.ExchangeRate{
		ID:           uuid.New(),
		FromCurrency: domain.CurrencyUSD,
		ToCurrency:   domain.CurrencyUSD,
		Rate:         decimal.NewFromInt(1),
		EffectiveAt:  time.Now(),
		Source:       "test",
	}
	require.NoError(t, rateRepo.Create(ctx, rate))

	sharedIdempotencyKey := uuid.New().String()

	workers := 5
	var wg sync.WaitGroup
	var successCount int32

	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			req := service.InternalPaymentRequest{
				IdempotencyKey: sharedIdempotencyKey,
				FromAccountID:  acc1.ID,
				ToAccountID:    acc2.ID,
				Amount:         "100",
				Currency:       "USD",
				Reference:      "IDEMP-TEST",
				Description:    "Idempotency test",
			}

			_, err := paymentService.ProcessInternalPayment(context.Background(), req)
			if err == nil {
				atomic.AddInt32(&successCount, 1)
			}
		}(i)
	}

	wg.Wait()

	t.Logf("Idempotency test: %d of %d requests returned success", successCount, workers)

	updatedAcc1, err := accountRepo.GetByID(ctx, acc1.ID)
	require.NoError(t, err)

	expectedBalance := decimal.NewFromInt(900)
	assert.True(t, updatedAcc1.Balance.Amount().Equal(expectedBalance),
		"Expected balance 900, got %s - only one transaction should have been processed", updatedAcc1.Balance.Amount().String())
}
