package handler

import (
	"context"
	"encoding/json"
	"net/http"
	"time"

	"github.com/user/multi-currency-processor/internal/api/dtos"
	"github.com/user/multi-currency-processor/internal/database"
)

type HealthHandler struct {
	db *database.DB
}

func NewHealthHandler(db *database.DB) *HealthHandler {
	return &HealthHandler{db: db}
}

func (h *HealthHandler) LivenessCheck(w http.ResponseWriter, r *http.Request) {
	response := dtos.HealthResponse{
		Status:    "ok",
		Timestamp: time.Now().UTC(),
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(response)
}

func (h *HealthHandler) ReadinessCheck(w http.ResponseWriter, r *http.Request) {
	checks := make(map[string]string)

	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()

	if err := h.db.HealthCheck(ctx); err != nil {
		checks["database"] = "unhealthy: " + err.Error()
		response := dtos.HealthResponse{
			Status:    "unhealthy",
			Timestamp: time.Now().UTC(),
			Checks:    checks,
		}
		w.WriteHeader(http.StatusServiceUnavailable)
		json.NewEncoder(w).Encode(response)
		return
	}
	checks["database"] = "healthy"

	response := dtos.HealthResponse{
		Status:    "ok",
		Timestamp: time.Now().UTC(),
		Checks:    checks,
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(response)
}
