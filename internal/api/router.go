package api

import (
	"github.com/go-chi/chi/v5"
	chiMiddleware "github.com/go-chi/chi/v5/middleware"
	httpSwagger "github.com/swaggo/http-swagger"

	"github.com/user/multi-currency-processor/internal/api/handler"
	"github.com/user/multi-currency-processor/internal/api/middleware"

	_ "github.com/user/multi-currency-processor/docs"
)

func NewRouter(
	healthHandler *handler.HealthHandler,
	paymentHandler *handler.PaymentHandler,
	accountHandler *handler.AccountHandler,
) *chi.Mux {
	r := chi.NewRouter()

	r.Use(middleware.Recovery)
	r.Use(middleware.RequestID)
	r.Use(middleware.Logging)
	r.Use(middleware.ContentType)
	r.Use(middleware.CORS)
	r.Use(chiMiddleware.RealIP)
	r.Use(chiMiddleware.Compress(5))

	r.Get("/swagger/*", httpSwagger.Handler(
		httpSwagger.URL("/swagger/doc.json"),
	))

	r.Mount("/health", healthRoutes(healthHandler))
	r.Mount("/api/v1", v1Routes(paymentHandler, accountHandler))

	return r
}

func healthRoutes(h *handler.HealthHandler) chi.Router {
	r := chi.NewRouter()
	r.Get("/live", h.LivenessCheck)
	r.Get("/ready", h.ReadinessCheck)
	return r
}

func v1Routes(ph *handler.PaymentHandler, ah *handler.AccountHandler) chi.Router {
	r := chi.NewRouter()

	r.Route("/payments", func(r chi.Router) {
		r.Post("/internal", ph.ProcessInternalPayment)
		r.Post("/external", ph.ProcessExternalPayment)
		r.Get("/{id}", ph.GetTransaction)
		r.Get("/{id}/ledger", ph.GetTransactionLedger)
	})

	r.Route("/accounts", func(r chi.Router) {
		r.Post("/", ah.CreateAccount)
		r.Post("/external", ah.CreateExternalAccount)
		r.Get("/", ah.ListAccounts)
		r.Get("/{id}", ah.GetAccount)
		r.Get("/{id}/balance", ah.GetAccountBalance)
		r.Get("/{id}/transactions", ah.GetAccountTransactions)
		r.Get("/{id}/ledger", ah.GetAccountLedger)
		r.Post("/{id}/freeze", ah.FreezeAccount)
		r.Post("/{id}/unfreeze", ah.UnfreezeAccount)
	})

	r.Get("/exchange-rates", ph.GetExchangeRates)
	r.Get("/currencies", ph.GetCurrencies)

	return r
}
