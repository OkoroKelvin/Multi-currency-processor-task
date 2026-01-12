package unit

import (
	"testing"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/user/multi-currency-processor/internal/domain"
)

const (
	testTxnAmount = "100.00"
)

func TestNewTransaction(t *testing.T) {
	fromID := uuid.New()
	toID := uuid.New()
	amount, _ := domain.NewMoneyFromString(testTxnAmount, domain.CurrencyUSD)
	convertedAmount, _ := domain.NewMoneyFromString("92.00", domain.CurrencyEUR)
	exchangeRate := decimal.NewFromFloat(0.92)

	t.Run("create valid transaction", func(t *testing.T) {
		txn, err := domain.NewTransaction(domain.NewTransactionParams{
			IdempotencyKey:  "idempotency-key-123",
			TransactionType: domain.TransactionTypeInternalTransfer,
			FromAccountID:   &fromID,
			ToAccountID:     &toID,
			Amount:          amount,
			ExchangeRate:    exchangeRate,
			ConvertedAmount: convertedAmount,
			Reference:       "INV-001",
			Description:     "Payment for invoice",
		})
		require.NoError(t, err)

		assert.NotEqual(t, uuid.Nil, txn.ID)
		assert.Equal(t, "idempotency-key-123", txn.IdempotencyKey)
		assert.Equal(t, domain.TransactionTypeInternalTransfer, txn.TransactionType)
		assert.Equal(t, domain.TransactionStatusPending, txn.Status)
		assert.Equal(t, &fromID, txn.FromAccountID)
		assert.Equal(t, &toID, txn.ToAccountID)
		assert.True(t, txn.Amount.Equals(amount))
		assert.True(t, txn.ExchangeRate.Equal(exchangeRate))
		assert.True(t, txn.ConvertedAmount.Equals(convertedAmount))
		assert.Equal(t, "INV-001", txn.Reference)
		assert.Nil(t, txn.CompletedAt)
	})

	t.Run("missing idempotency key fails", func(t *testing.T) {
		_, err := domain.NewTransaction(domain.NewTransactionParams{
			IdempotencyKey:  "",
			TransactionType: domain.TransactionTypeInternalTransfer,
			FromAccountID:   &fromID,
			ToAccountID:     &toID,
			Amount:          amount,
			ExchangeRate:    exchangeRate,
			ConvertedAmount: convertedAmount,
		})
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "idempotency key")
	})

	t.Run("missing both accounts fails", func(t *testing.T) {
		_, err := domain.NewTransaction(domain.NewTransactionParams{
			IdempotencyKey:  "key",
			TransactionType: domain.TransactionTypeInternalTransfer,
			Amount:          amount,
			ExchangeRate:    exchangeRate,
			ConvertedAmount: convertedAmount,
		})
		assert.Error(t, err)
	})

	t.Run("zero amount fails", func(t *testing.T) {
		zeroAmount := domain.Zero(domain.CurrencyUSD)
		_, err := domain.NewTransaction(domain.NewTransactionParams{
			IdempotencyKey:  "key",
			TransactionType: domain.TransactionTypeInternalTransfer,
			FromAccountID:   &fromID,
			ToAccountID:     &toID,
			Amount:          zeroAmount,
			ExchangeRate:    exchangeRate,
			ConvertedAmount: convertedAmount,
		})
		assert.Error(t, err)
	})
}

func TestTransactionStateMachine(t *testing.T) {
	createTransaction := func() *domain.Transaction {
		fromID := uuid.New()
		toID := uuid.New()
		amount, _ := domain.NewMoneyFromString(testTxnAmount, domain.CurrencyUSD)
		txn, _ := domain.NewTransaction(domain.NewTransactionParams{
			IdempotencyKey:  "key",
			TransactionType: domain.TransactionTypeInternalTransfer,
			FromAccountID:   &fromID,
			ToAccountID:     &toID,
			Amount:          amount,
			ExchangeRate:    decimal.NewFromInt(1),
			ConvertedAmount: amount,
		})
		return txn
	}

	t.Run("pending -> processing", func(t *testing.T) {
		txn := createTransaction()

		processing, err := txn.MarkProcessing()
		require.NoError(t, err)

		assert.Equal(t, domain.TransactionStatusProcessing, processing.Status)
		assert.Equal(t, domain.TransactionStatusPending, txn.Status) // Original unchanged
	})

	t.Run("pending -> completed", func(t *testing.T) {
		txn := createTransaction()

		completed, err := txn.Complete()
		require.NoError(t, err)

		assert.Equal(t, domain.TransactionStatusCompleted, completed.Status)
		assert.NotNil(t, completed.CompletedAt)
	})

	t.Run("processing -> completed", func(t *testing.T) {
		txn := createTransaction()
		processing, _ := txn.MarkProcessing()

		completed, err := processing.Complete()
		require.NoError(t, err)

		assert.Equal(t, domain.TransactionStatusCompleted, completed.Status)
		assert.NotNil(t, completed.CompletedAt)
	})

	t.Run("pending -> failed", func(t *testing.T) {
		txn := createTransaction()

		failed, err := txn.Fail("Insufficient funds")
		require.NoError(t, err)

		assert.Equal(t, domain.TransactionStatusFailed, failed.Status)
		assert.Equal(t, "Insufficient funds", failed.FailureReason)
		assert.NotNil(t, failed.CompletedAt)
	})

	t.Run("completed -> reversed", func(t *testing.T) {
		txn := createTransaction()
		completed, _ := txn.Complete()

		reversed, err := completed.Reverse()
		require.NoError(t, err)

		assert.Equal(t, domain.TransactionStatusReversed, reversed.Status)
	})

	t.Run("completed -> completed fails", func(t *testing.T) {
		txn := createTransaction()
		completed, _ := txn.Complete()

		_, err := completed.Complete()
		assert.Error(t, err)
	})

	t.Run("failed -> completed fails", func(t *testing.T) {
		txn := createTransaction()
		failed, _ := txn.Fail("Error")

		_, err := failed.Complete()
		assert.Error(t, err)
	})

	t.Run("pending -> reversed fails", func(t *testing.T) {
		txn := createTransaction()

		_, err := txn.Reverse()
		assert.Error(t, err)
	})
}

func TestTransactionCrossCurrency(t *testing.T) {
	fromID := uuid.New()
	toID := uuid.New()
	amount, _ := domain.NewMoneyFromString(testTxnAmount, domain.CurrencyUSD)
	convertedAmount, _ := domain.NewMoneyFromString("92.00", domain.CurrencyEUR)

	t.Run("cross currency transaction", func(t *testing.T) {
		txn, _ := domain.NewTransaction(domain.NewTransactionParams{
			IdempotencyKey:  "key",
			TransactionType: domain.TransactionTypeInternalTransfer,
			FromAccountID:   &fromID,
			ToAccountID:     &toID,
			Amount:          amount,
			ExchangeRate:    decimal.NewFromFloat(0.92),
			ConvertedAmount: convertedAmount,
		})

		assert.True(t, txn.IsCrossCurrency())
		assert.Equal(t, domain.CurrencyUSD, txn.Currency)
		assert.Equal(t, domain.CurrencyEUR, txn.ConvertedCurrency)
	})

	t.Run("same currency transaction", func(t *testing.T) {
		txn, _ := domain.NewTransaction(domain.NewTransactionParams{
			IdempotencyKey:  "key",
			TransactionType: domain.TransactionTypeInternalTransfer,
			FromAccountID:   &fromID,
			ToAccountID:     &toID,
			Amount:          amount,
			ExchangeRate:    decimal.NewFromInt(1),
			ConvertedAmount: amount,
		})

		assert.False(t, txn.IsCrossCurrency())
	})
}

func TestNewLedgerEntry(t *testing.T) {
	transactionID := uuid.New()
	accountID := uuid.New()
	amount, _ := domain.NewMoneyFromString(testTxnAmount, domain.CurrencyUSD)
	balanceAfter, _ := domain.NewMoneyFromString("900.00", domain.CurrencyUSD)

	t.Run("create debit entry", func(t *testing.T) {
		entry, err := domain.NewLedgerEntry(
			transactionID,
			accountID,
			domain.EntryTypeDebit,
			amount,
			balanceAfter,
			"Transfer to ACC-002",
		)
		require.NoError(t, err)

		assert.NotEqual(t, uuid.Nil, entry.ID)
		assert.Equal(t, transactionID, entry.TransactionID)
		assert.Equal(t, accountID, entry.AccountID)
		assert.Equal(t, domain.EntryTypeDebit, entry.EntryType)
		assert.True(t, entry.IsDebit())
		assert.False(t, entry.IsCredit())
		assert.True(t, entry.Amount.Equals(amount))
		assert.True(t, entry.BalanceAfter.Equals(balanceAfter))
	})

	t.Run("create credit entry", func(t *testing.T) {
		entry, err := domain.NewLedgerEntry(
			transactionID,
			accountID,
			domain.EntryTypeCredit,
			amount,
			balanceAfter,
			"Transfer from ACC-001",
		)
		require.NoError(t, err)

		assert.Equal(t, domain.EntryTypeCredit, entry.EntryType)
		assert.True(t, entry.IsCredit())
		assert.False(t, entry.IsDebit())
	})

	t.Run("zero amount fails", func(t *testing.T) {
		zeroAmount := domain.Zero(domain.CurrencyUSD)
		_, err := domain.NewLedgerEntry(
			transactionID,
			accountID,
			domain.EntryTypeDebit,
			zeroAmount,
			balanceAfter,
			"",
		)
		assert.Error(t, err)
	})
}
