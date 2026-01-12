package integration

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/user/multi-currency-processor/internal/api"
	"github.com/user/multi-currency-processor/internal/api/handler"
	"github.com/user/multi-currency-processor/internal/config"
	"github.com/user/multi-currency-processor/internal/database"
	"github.com/user/multi-currency-processor/internal/repository/postgres"
	"github.com/user/multi-currency-processor/internal/service"
)

func setupTestApp(t *testing.T) (http.Handler, *database.DB) {
	dsn := os.Getenv(testDBDSNEnvVar)
	if dsn == "" {
		t.Skip(testDBDSNNotSetMsg)
	}

	cfg := &config.Config{
		Database: config.DatabaseConfig{URL: dsn},
	}

	db, err := database.New(cfg.Database)
	require.NoError(t, err)

	_, err = db.DB.Exec(`
		DROP TABLE IF EXISTS idempotency_keys CASCADE;
		DROP TABLE IF EXISTS exchange_rates CASCADE;
		DROP TABLE IF EXISTS ledger_entries CASCADE;
		DROP TABLE IF EXISTS transactions CASCADE;
		DROP TABLE IF EXISTS accounts CASCADE;
		DROP TABLE IF EXISTS users CASCADE;
	`)
	require.NoError(t, err)

	err = db.RunMigrations("../../internal/database/migrations")
	require.NoError(t, err)

	_, err = db.DB.Exec("INSERT INTO exchange_rates (from_currency, to_currency, rate, created_at) VALUES ($1, $2, $3, $4) ON CONFLICT (from_currency, to_currency, effective_at) DO UPDATE SET rate = EXCLUDED.rate", "USD", "EUR", 0.92, time.Now())
	require.NoError(t, err)
	_, err = db.DB.Exec("INSERT INTO exchange_rates (from_currency, to_currency, rate, created_at) VALUES ($1, $2, $3, $4) ON CONFLICT (from_currency, to_currency, effective_at) DO UPDATE SET rate = EXCLUDED.rate", "USD", "GBP", 0.75, time.Now())
	require.NoError(t, err)

	accountRepo := postgres.NewAccountRepository(db.DB)
	txnRepo := postgres.NewTransactionRepository(db.DB)
	ledgerRepo := postgres.NewLedgerRepository(db.DB)
	userRepo := postgres.NewUserRepository(db.DB)
	rateRepo := postgres.NewExchangeRateRepository(db.DB)
	idempRepo := postgres.NewIdempotencyRepository(db.DB)

	idempService := service.NewIdempotencyService(idempRepo, time.Hour)
	accountService := service.NewAccountService(accountRepo, userRepo, ledgerRepo)
	currencyService := service.NewCurrencyService(rateRepo)
	paymentService := service.NewPaymentService(db.DB, accountRepo, txnRepo, ledgerRepo, rateRepo, idempService)

	accountHandler := handler.NewAccountHandler(accountService, nil)
	paymentHandler := handler.NewPaymentHandler(paymentService, currencyService)
	healthHandler := handler.NewHealthHandler(db)

	router := api.NewRouter(healthHandler, paymentHandler, accountHandler)
	return router, db
}

func setupTestDependencies(t *testing.T) (http.Handler, *database.DB, *service.AccountService) {
	router, db := setupTestApp(t)
	accountRepo := postgres.NewAccountRepository(db.DB)
	userRepo := postgres.NewUserRepository(db.DB)
	ledgerRepo := postgres.NewLedgerRepository(db.DB)

	accountService := service.NewAccountService(accountRepo, userRepo, ledgerRepo)
	return router, db, accountService
}

func createTestUser(t *testing.T, db *database.DB, name, email string) uuid.UUID {
	id := uuid.New()
	_, err := db.DB.Exec("INSERT INTO users (id, full_name, email, created_at, updated_at) VALUES ($1, $2, $3, NOW(), NOW())", id, name+" Doe", email)
	require.NoError(t, err)
	return id
}

func createTestAccount(t *testing.T, db *database.DB, userID uuid.UUID, currency string, balance string) uuid.UUID {
	id := uuid.New()
	accountNumber := fmt.Sprintf("ACC-%s", id.String()[:8])
	_, err := db.DB.Exec("INSERT INTO accounts (id, user_id, account_number, currency, balance, account_type, status, version, created_at, updated_at) VALUES ($1, $2, $3, $4, $5, $6, $7, 1, NOW(), NOW())",
		id, userID, accountNumber, currency, balance, "checking", "active")
	require.NoError(t, err)
	return id
}

func createExternalAccount(t *testing.T, db *database.DB) uuid.UUID {
	id := uuid.New()
	_, err := db.DB.Exec("INSERT INTO accounts (id, account_number, currency, account_type, status, version, created_at, updated_at, is_external, external_bank_code, external_account_number, external_account_name) VALUES ($1, 'EXT-001', 'USD', 'external', 'active', 1, NOW(), NOW(), true, 'CHASE', '1234567890', 'Test Vendor')", id)
	require.NoError(t, err)
	return id
}

func TestAPIScenarios(t *testing.T) {
	router, db, _ := setupTestDependencies(t)
	defer db.Close()

	userA := createTestUser(t, db, "UserA", "usera@test.com")
	userB := createTestUser(t, db, "UserB", "userb@test.com")

	accountA := createTestAccount(t, db, userA, "USD", "1000.00")
	accountB := createTestAccount(t, db, userB, "USD", "50.00")
	accountBEUR := createTestAccount(t, db, userB, "EUR", "0.00")

	t.Run("Scenario 1: Internal Transfer (Same Currency)", func(t *testing.T) {
		reqBody := map[string]interface{}{
			"from_account_id": accountA.String(),
			"to_account_id":   accountB.String(),
			"amount":          "100.00",
			"currency":        "USD",
			"idempotency_key": "scenario-1-key",
			"reference":       "ref-1",
			"description":     "Test Transfer",
		}
		body, _ := json.Marshal(reqBody)
		req := httptest.NewRequest("POST", "/api/v1/payments/internal", bytes.NewBuffer(body))
		req.Header.Set("Content-Type", "application/json")
		rr := httptest.NewRecorder()

		router.ServeHTTP(rr, req)

		if rr.Code != http.StatusCreated {
			t.Fatalf("Expected 201 Created, got %d. Body: %s", rr.Code, rr.Body.String())
		}

		var resp map[string]interface{}
		json.NewDecoder(rr.Body).Decode(&resp)

		assert.Equal(t, "completed", resp["status"])

		var balA, balB decimal.Decimal
		db.DB.QueryRow("SELECT balance FROM accounts WHERE id = $1", accountA).Scan(&balA)
		db.DB.QueryRow("SELECT balance FROM accounts WHERE id = $1", accountB).Scan(&balB)

		assert.True(t, balA.Equal(decimal.NewFromInt(900)), "UserA Balance mismatch")

		assert.True(t, balB.Equal(decimal.NewFromInt(150)), "UserB Balance mismatch")
	})

	t.Run("Scenario 2: Internal Transfer (Cross Currency)", func(t *testing.T) {

		reqBody := map[string]interface{}{
			"from_account_id": accountA.String(),
			"to_account_id":   accountBEUR.String(),
			"amount":          "100.00",
			"currency":        "USD",
			"idempotency_key": "scenario-2-key",
			"reference":       "ref-2",
			"description":     "Cross Currency Transfer",
		}
		body, _ := json.Marshal(reqBody)
		req := httptest.NewRequest("POST", "/api/v1/payments/internal", bytes.NewBuffer(body))
		req.Header.Set("Content-Type", "application/json")
		rr := httptest.NewRecorder()

		router.ServeHTTP(rr, req)

		if rr.Code != http.StatusCreated {
			t.Fatalf("Expected 201 Created, got %d. Body: %s", rr.Code, rr.Body.String())
		}

		var balA, balBEur decimal.Decimal
		db.DB.QueryRow("SELECT balance FROM accounts WHERE id = $1", accountA).Scan(&balA)
		db.DB.QueryRow("SELECT balance FROM accounts WHERE id = $1", accountBEUR).Scan(&balBEur)

		assert.True(t, balA.Equal(decimal.NewFromInt(800)), "UserA Balance mismatch")
		assert.True(t, balBEur.Equal(decimal.NewFromFloat(92.00)), "UserB EUR Balance mismatch")
	})

	t.Run("Scenario 3: External Transfer", func(t *testing.T) {
		externalAcc := createExternalAccount(t, db)

		reqBody := map[string]interface{}{
			"from_account_id": accountA.String(),
			"to_account_id":   externalAcc.String(),
			"amount":          "50.00",
			"currency":        "USD",
			"idempotency_key": "scenario-3-key",
			"reference":       "ref-3",
			"description":     "External Payment",
		}
		body, _ := json.Marshal(reqBody)
		req := httptest.NewRequest("POST", "/api/v1/payments/external", bytes.NewBuffer(body))
		req.Header.Set("Content-Type", "application/json")
		rr := httptest.NewRecorder()

		router.ServeHTTP(rr, req)

		if rr.Code != http.StatusCreated {
			t.Fatalf("Expected 201 Created, got %d. Body: %s", rr.Code, rr.Body.String())
		}

		var balA decimal.Decimal
		db.DB.QueryRow("SELECT balance FROM accounts WHERE id = $1", accountA).Scan(&balA)

		assert.True(t, balA.Equal(decimal.NewFromFloat(750.00)), "UserA Balance mismatch")
	})

	t.Run("Scenario 4: Idempotency", func(t *testing.T) {
		reqBody := map[string]interface{}{
			"from_account_id": accountA.String(),
			"to_account_id":   accountB.String(),
			"amount":          "100.00",
			"currency":        "USD",
			"idempotency_key": "scenario-1-key",
			"reference":       "ref-1",
			"description":     "Test Transfer",
		}
		body, _ := json.Marshal(reqBody)
		req := httptest.NewRequest("POST", "/api/v1/payments/internal", bytes.NewBuffer(body))
		req.Header.Set("Content-Type", "application/json")
		rr := httptest.NewRecorder()

		router.ServeHTTP(rr, req)

		if rr.Code != http.StatusOK {
			t.Fatalf("Expected 200 OK, got %d. Body: %s", rr.Code, rr.Body.String())
		}

		var resp map[string]interface{}
		json.NewDecoder(rr.Body).Decode(&resp)

		assert.Equal(t, "completed", resp["status"])
		assert.Equal(t, "scenario-1-key", resp["idempotency_key"])

		var balA decimal.Decimal
		db.DB.QueryRow("SELECT balance FROM accounts WHERE id = $1", accountA).Scan(&balA)
		assert.True(t, balA.Equal(decimal.NewFromFloat(750.00)), "UserA Balance changed on replay")
	})

	t.Run("Scenario 5: External Transfer (Cross Currency)", func(t *testing.T) {
		externalAccGBP := createExternalAccountWithCurrency(t, db, "GBP")

		reqBody := map[string]interface{}{
			"from_account_id": accountA.String(),
			"to_account_id":   externalAccGBP.String(),
			"amount":          "100.00",
			"currency":        "USD",
			"idempotency_key": "scenario-5-key",
			"reference":       "ref-5",
			"description":     "Cross Currency External Payment",
		}
		body, _ := json.Marshal(reqBody)
		req := httptest.NewRequest("POST", "/api/v1/payments/external", bytes.NewBuffer(body))
		req.Header.Set("Content-Type", "application/json")
		rr := httptest.NewRecorder()

		router.ServeHTTP(rr, req)

		if rr.Code != http.StatusCreated {
			t.Fatalf("Expected 201 Created, got %d. Body: %s", rr.Code, rr.Body.String())
		}

		var resp map[string]interface{}
		json.NewDecoder(rr.Body).Decode(&resp)

		assert.Equal(t, "completed", resp["status"])

		var balA decimal.Decimal
		db.DB.QueryRow("SELECT balance FROM accounts WHERE id = $1", accountA).Scan(&balA)

		assert.True(t, balA.Equal(decimal.NewFromFloat(650.00)), "UserA Balance mismatch after Cross-Currency External")
	})
}

func createExternalAccountWithCurrency(t *testing.T, db *database.DB, currency string) uuid.UUID {
	id := uuid.New()
	_, err := db.DB.Exec("INSERT INTO accounts (id, account_number, currency, account_type, status, version, created_at, updated_at, is_external, external_bank_code, external_account_number, external_account_name) VALUES ($1, $2, $3, 'external', 'active', 1, NOW(), NOW(), true, 'CHASE', '999999', 'Foreign Vendor')", id, "EXT-"+currency, currency)
	require.NoError(t, err)
	return id
}
