package integration

import (
	"context"
	"database/sql"
	"os"
	"testing"
	"time"

	"github.com/google/uuid"
	_ "github.com/lib/pq"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/user/multi-currency-processor/internal/domain"
	"github.com/user/multi-currency-processor/internal/repository/postgres"
)

const (
	testDBDSNEnvVar    = "TEST_DB_DSN"
	testDBDSNNotSetMsg = "TEST_DB_DSN not set"
)

func getTestDB(t *testing.T) *sql.DB {
	dsn := os.Getenv(testDBDSNEnvVar)
	if dsn == "" {
		t.Skip(testDBDSNNotSetMsg)
	}

	db, err := sql.Open("postgres", dsn)
	require.NoError(t, err)
	return db
}

func TestAccountRepositoryCreateAccount(t *testing.T) {
	db := getTestDB(t)
	defer db.Close()

	_, err := db.Exec("TRUNCATE TABLE accounts, users CASCADE")
	require.NoError(t, err)

	repo := postgres.NewAccountRepository(db)
	userRepo := postgres.NewUserRepository(db)

	ctx := context.Background()

	user := domain.NewUser("test@example.com", "Test User")
	err = userRepo.Create(ctx, user)
	require.NoError(t, err)

	t.Run("CreateAccountSuccess", func(t *testing.T) {
		balance, _ := domain.NewMoneyFromString("1000.00", domain.CurrencyUSD)
		acc := &domain.Account{
			ID:            uuid.New(),
			UserID:        &user.ID,
			AccountNumber: "1234567890",
			Currency:      domain.CurrencyUSD,
			Balance:       balance,
			AccountType:   domain.AccountTypeSavings,
			Status:        domain.AccountStatusActive,
			Version:       1,
			CreatedAt:     time.Now(),
			UpdatedAt:     time.Now(),
		}

		err := repo.Create(ctx, acc)
		assert.NoError(t, err)

		fetched, err := repo.GetByID(ctx, acc.ID)
		assert.NoError(t, err)
		assert.Equal(t, acc.AccountNumber, fetched.AccountNumber)
	})

	t.Run("GetByAccountNumber", func(t *testing.T) {
		fetched, err := repo.GetByAccountNumber(ctx, "1234567890")
		assert.NoError(t, err)
		assert.NotNil(t, fetched)
		assert.Equal(t, "1234567890", fetched.AccountNumber)
	})
}

func TestUserRepositoryOperations(t *testing.T) {
	db := getTestDB(t)
	defer db.Close()

	_, err := db.Exec("TRUNCATE TABLE users CASCADE")
	require.NoError(t, err)

	repo := postgres.NewUserRepository(db)
	ctx := context.Background()

	t.Run("CreateAndGetUser", func(t *testing.T) {
		user := domain.NewUser("user@example.com", "John Doe")
		err := repo.Create(ctx, user)
		require.NoError(t, err)

		fetched, err := repo.GetByID(ctx, user.ID)
		require.NoError(t, err)
		assert.Equal(t, user.Email, fetched.Email)
		assert.Equal(t, user.FullName, fetched.FullName)
	})

	t.Run("GetByEmail", func(t *testing.T) {
		fetched, err := repo.GetByEmail(ctx, "user@example.com")
		require.NoError(t, err)
		assert.NotNil(t, fetched)
		assert.Equal(t, "John Doe", fetched.FullName)
	})

	t.Run("ListUsers", func(t *testing.T) {
		users, err := repo.List(ctx, 10, 0)
		require.NoError(t, err)
		assert.GreaterOrEqual(t, len(users), 1)
	})
}
