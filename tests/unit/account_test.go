package unit

import (
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/user/multi-currency-processor/internal/domain"
)

const (
	testAccNo      = "ACC-001"
	testBalance100 = "100.00"
)

func TestNewAccount(t *testing.T) {
	userID := uuid.New()

	t.Run("create checking account", func(t *testing.T) {
		account, err := domain.NewAccount(userID, testAccNo, domain.CurrencyUSD, domain.AccountTypeChecking)
		require.NoError(t, err)

		assert.NotEqual(t, uuid.Nil, account.ID)
		assert.Equal(t, &userID, account.UserID)
		assert.Equal(t, testAccNo, account.AccountNumber)
		assert.Equal(t, domain.CurrencyUSD, account.Currency)
		assert.True(t, account.Balance.IsZero())
		assert.Equal(t, domain.AccountTypeChecking, account.AccountType)
		assert.False(t, account.IsExternal)
		assert.Equal(t, domain.AccountStatusActive, account.Status)
		assert.Equal(t, 1, account.Version)
	})

	t.Run("invalid currency fails", func(t *testing.T) {
		_, err := domain.NewAccount(userID, testAccNo, domain.Currency("INVALID"), domain.AccountTypeChecking)
		assert.Error(t, err)
	})
}

func TestNewExternalAccount(t *testing.T) {
	t.Run("create external account", func(t *testing.T) {
		account, err := domain.NewExternalAccount("EXT-001", domain.CurrencyUSD, "CHASE", "****1234", "Vendor Inc")
		require.NoError(t, err)

		assert.NotEqual(t, uuid.Nil, account.ID)
		assert.Nil(t, account.UserID)
		assert.Equal(t, "EXT-001", account.AccountNumber)
		assert.Equal(t, domain.CurrencyUSD, account.Currency)
		assert.True(t, account.IsExternal)
		assert.Equal(t, domain.AccountTypeExternal, account.AccountType)
		assert.Equal(t, "CHASE", account.ExternalBankCode)
		assert.Equal(t, "****1234", account.ExternalAccountNumber)
		assert.Equal(t, "Vendor Inc", account.ExternalAccountName)
	})
}

func TestAccountDebit(t *testing.T) {
	userID := uuid.New()

	setupAccount := func(balance string) *domain.Account {
		account, _ := domain.NewAccount(userID, testAccNo, domain.CurrencyUSD, domain.AccountTypeChecking)
		if balance != "0" {
			balanceMoney, _ := domain.NewMoneyFromString(balance, domain.CurrencyUSD)
			account.Balance = balanceMoney
		}
		return account
	}

	t.Run("successful debit", func(t *testing.T) {
		account := setupAccount(testBalance100)
		amount, _ := domain.NewMoneyFromString("30.00", domain.CurrencyUSD)

		updated, err := account.Debit(amount)
		require.NoError(t, err)

		expected, _ := domain.NewMoneyFromString("70.00", domain.CurrencyUSD)
		assert.True(t, updated.Balance.Equals(expected))
		assert.Equal(t, account.Version+1, updated.Version)

		originalBalance, _ := domain.NewMoneyFromString(testBalance100, domain.CurrencyUSD)
		assert.True(t, account.Balance.Equals(originalBalance))
	})

	t.Run("insufficient balance fails", func(t *testing.T) {
		account := setupAccount("50.00")
		amount, _ := domain.NewMoneyFromString(testBalance100, domain.CurrencyUSD)

		_, err := account.Debit(amount)
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "insufficient balance")
	})

	t.Run("currency mismatch fails", func(t *testing.T) {
		account := setupAccount(testBalance100)
		amount, _ := domain.NewMoneyFromString("30.00", domain.CurrencyEUR)

		_, err := account.Debit(amount)
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "currency mismatch")
	})

	t.Run("zero amount fails", func(t *testing.T) {
		account := setupAccount(testBalance100)
		amount := domain.Zero(domain.CurrencyUSD)

		_, err := account.Debit(amount)
		assert.Error(t, err)
	})

	t.Run("frozen account fails", func(t *testing.T) {
		account := setupAccount(testBalance100)
		frozen, _ := account.Freeze()
		amount, _ := domain.NewMoneyFromString("30.00", domain.CurrencyUSD)

		_, err := frozen.Debit(amount)
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "not active")
	})
}

func TestAccountCredit(t *testing.T) {
	userID := uuid.New()

	t.Run("successful credit", func(t *testing.T) {
		account, _ := domain.NewAccount(userID, testAccNo, domain.CurrencyUSD, domain.AccountTypeChecking)
		balance, _ := domain.NewMoneyFromString(testBalance100, domain.CurrencyUSD)
		account.Balance = balance

		amount, _ := domain.NewMoneyFromString("50.00", domain.CurrencyUSD)
		updated, err := account.Credit(amount)
		require.NoError(t, err)

		expected, _ := domain.NewMoneyFromString("150.00", domain.CurrencyUSD)
		assert.True(t, updated.Balance.Equals(expected))
	})

	t.Run("credit to zero balance", func(t *testing.T) {
		account, _ := domain.NewAccount(userID, testAccNo, domain.CurrencyUSD, domain.AccountTypeChecking)

		amount, _ := domain.NewMoneyFromString(testBalance100, domain.CurrencyUSD)
		updated, err := account.Credit(amount)
		require.NoError(t, err)

		assert.True(t, updated.Balance.Equals(amount))
	})
}

func TestAccountFreeze(t *testing.T) {
	userID := uuid.New()

	t.Run("freeze active account", func(t *testing.T) {
		account, _ := domain.NewAccount(userID, testAccNo, domain.CurrencyUSD, domain.AccountTypeChecking)

		frozen, err := account.Freeze()
		require.NoError(t, err)

		assert.Equal(t, domain.AccountStatusFrozen, frozen.Status)
		assert.Equal(t, domain.AccountStatusActive, account.Status)
	})

	t.Run("freeze closed account fails", func(t *testing.T) {
		account, _ := domain.NewAccount(userID, testAccNo, domain.CurrencyUSD, domain.AccountTypeChecking)
		account.Status = domain.AccountStatusClosed

		_, err := account.Freeze()
		assert.Error(t, err)
	})
}

func TestAccountUnfreeze(t *testing.T) {
	userID := uuid.New()

	t.Run("unfreeze frozen account", func(t *testing.T) {
		account, _ := domain.NewAccount(userID, testAccNo, domain.CurrencyUSD, domain.AccountTypeChecking)
		frozen, _ := account.Freeze()

		unfrozen, err := frozen.Unfreeze()
		require.NoError(t, err)

		assert.Equal(t, domain.AccountStatusActive, unfrozen.Status)
	})

	t.Run("unfreeze active account fails", func(t *testing.T) {
		account, _ := domain.NewAccount(userID, testAccNo, domain.CurrencyUSD, domain.AccountTypeChecking)

		_, err := account.Unfreeze()
		assert.Error(t, err)
	})
}

func TestAccountClose(t *testing.T) {
	userID := uuid.New()

	t.Run("close account with zero balance", func(t *testing.T) {
		account, _ := domain.NewAccount(userID, testAccNo, domain.CurrencyUSD, domain.AccountTypeChecking)

		closed, err := account.Close()
		require.NoError(t, err)

		assert.Equal(t, domain.AccountStatusClosed, closed.Status)
	})

	t.Run("close account with balance fails", func(t *testing.T) {
		account, _ := domain.NewAccount(userID, testAccNo, domain.CurrencyUSD, domain.AccountTypeChecking)
		balance, _ := domain.NewMoneyFromString(testBalance100, domain.CurrencyUSD)
		account.Balance = balance

		_, err := account.Close()
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "non-zero balance")
	})
}
