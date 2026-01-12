package app

import (
	"fmt"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/user/multi-currency-processor/internal/api"
	"github.com/user/multi-currency-processor/internal/api/handler"
	"github.com/user/multi-currency-processor/internal/config"
	"github.com/user/multi-currency-processor/internal/database"
	"github.com/user/multi-currency-processor/internal/repository/postgres"
	"github.com/user/multi-currency-processor/internal/service"
)

type App struct {
	Config *config.Config
	DB     *database.DB
	Router chi.Router
}

func New(cfg *config.Config) (*App, error) {
	db, err := database.New(cfg.Database)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to database: %w", err)
	}

	if err := runMigrations(db); err != nil {
		return nil, fmt.Errorf("failed to run migrations: %w", err)
	}

	router := wireDependencies(db, cfg)

	return &App{
		Config: cfg,
		DB:     db,
		Router: router,
	}, nil
}

func (a *App) Handler() http.Handler {
	return a.Router
}

func (a *App) Close() error {
	if a.DB != nil {
		return a.DB.Close()
	}
	return nil
}

func runMigrations(db *database.DB) error {
	err := db.RunMigrations("./migrations")
	if err == nil {
		return nil
	}
	return db.RunMigrations("./internal/database/migrations")
}

func wireDependencies(db *database.DB, cfg *config.Config) chi.Router {
	accountRepo := postgres.NewAccountRepository(db.DB)
	transactionRepo := postgres.NewTransactionRepository(db.DB)
	ledgerRepo := postgres.NewLedgerRepository(db.DB)
	userRepo := postgres.NewUserRepository(db.DB)
	exchangeRateRepo := postgres.NewExchangeRateRepository(db.DB)
	idempotencyRepo := postgres.NewIdempotencyRepository(db.DB)

	idempotencyService := service.NewIdempotencyService(idempotencyRepo, cfg.App.IdempotencyKeyTTL)
	paymentService := service.NewPaymentService(
		db.DB,
		accountRepo,
		transactionRepo,
		ledgerRepo,
		exchangeRateRepo,
		idempotencyService,
	)
	currencyService := service.NewCurrencyService(exchangeRateRepo)
	accountService := service.NewAccountService(accountRepo, userRepo, ledgerRepo)

	healthHandler := handler.NewHealthHandler(db)
	paymentHandler := handler.NewPaymentHandler(paymentService, currencyService)
	accountHandler := handler.NewAccountHandler(accountService, paymentService)

	return api.NewRouter(
		healthHandler,
		paymentHandler,
		accountHandler,
	)
}
