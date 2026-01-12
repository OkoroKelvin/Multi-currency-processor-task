package integration

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/user/multi-currency-processor/internal/api"
	"github.com/user/multi-currency-processor/internal/api/handler"
	"github.com/user/multi-currency-processor/internal/config"
	"github.com/user/multi-currency-processor/internal/database"
	"github.com/user/multi-currency-processor/internal/repository/postgres"
	"github.com/user/multi-currency-processor/internal/service"
)

func getTestDSN(t *testing.T) string {
	dsn := os.Getenv(testDBDSNEnvVar)
	if dsn == "" {
		t.Skip(testDBDSNNotSetMsg)
	}
	return dsn
}

func TestAPIHealthCheckLiveness(t *testing.T) {
	dsn := getTestDSN(t)

	cfg := &config.Config{
		Database: config.DatabaseConfig{
			URL: dsn,
		},
	}

	db, err := database.New(cfg.Database)
	require.NoError(t, err)
	defer db.Close()

	h := handler.NewHealthHandler(db)
	router := api.NewRouter(h, nil, nil)

	req := httptest.NewRequest("GET", "/health/live", nil)
	rr := httptest.NewRecorder()

	router.ServeHTTP(rr, req)

	assert.Equal(t, http.StatusOK, rr.Code)

	var response map[string]interface{}
	err = json.NewDecoder(rr.Body).Decode(&response)
	require.NoError(t, err)
	assert.Equal(t, "ok", response["status"])
}

func TestAPIHealthCheckReadiness(t *testing.T) {
	dsn := getTestDSN(t)

	cfg := &config.Config{
		Database: config.DatabaseConfig{
			URL: dsn,
		},
	}

	db, err := database.New(cfg.Database)
	require.NoError(t, err)
	defer db.Close()

	h := handler.NewHealthHandler(db)
	router := api.NewRouter(h, nil, nil)

	req := httptest.NewRequest("GET", "/health/ready", nil)
	rr := httptest.NewRecorder()

	router.ServeHTTP(rr, req)

	assert.Equal(t, http.StatusOK, rr.Code)

	var response map[string]interface{}
	err = json.NewDecoder(rr.Body).Decode(&response)
	require.NoError(t, err)
	assert.Equal(t, "ok", response["status"])
}

func TestAPICreateAccountValidation(t *testing.T) {
	dsn := getTestDSN(t)

	cfg := &config.Config{
		Database: config.DatabaseConfig{
			URL: dsn,
		},
	}

	db, err := database.New(cfg.Database)
	require.NoError(t, err)
	defer db.Close()

	accountRepo := postgres.NewAccountRepository(db.DB)
	userRepo := postgres.NewUserRepository(db.DB)
	ledgerRepo := postgres.NewLedgerRepository(db.DB)

	accountService := service.NewAccountService(accountRepo, userRepo, ledgerRepo)
	accountHandler := handler.NewAccountHandler(accountService, nil)

	healthHandler := handler.NewHealthHandler(db)
	router := api.NewRouter(healthHandler, nil, accountHandler)

	t.Run("InvalidRequestBody", func(t *testing.T) {
		req := httptest.NewRequest("POST", "/api/v1/accounts/", bytes.NewBufferString("invalid json"))
		req.Header.Set("Content-Type", "application/json")
		rr := httptest.NewRecorder()

		router.ServeHTTP(rr, req)

		assert.Equal(t, http.StatusBadRequest, rr.Code)
	})

	t.Run("MissingRequiredFields", func(t *testing.T) {
		body := map[string]interface{}{
			"currency": "USD",
		}
		jsonBody, _ := json.Marshal(body)

		req := httptest.NewRequest("POST", "/api/v1/accounts/", bytes.NewBuffer(jsonBody))
		req.Header.Set("Content-Type", "application/json")
		rr := httptest.NewRecorder()

		router.ServeHTTP(rr, req)

		assert.Equal(t, http.StatusBadRequest, rr.Code)
	})
}
