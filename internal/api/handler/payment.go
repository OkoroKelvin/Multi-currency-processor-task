package handler

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"github.com/user/multi-currency-processor/internal/api/dtos"
	"github.com/user/multi-currency-processor/internal/constants"
	"github.com/user/multi-currency-processor/internal/domain"
	"github.com/user/multi-currency-processor/internal/service"
	"github.com/user/multi-currency-processor/pkg/apierror"
)

type PaymentHandler struct {
	paymentService  *service.PaymentService
	currencyService *service.CurrencyService
}

func NewPaymentHandler(paymentService *service.PaymentService, currencyService *service.CurrencyService) *PaymentHandler {
	return &PaymentHandler{
		paymentService:  paymentService,
		currencyService: currencyService,
	}
}

func (h *PaymentHandler) ProcessInternalPayment(w http.ResponseWriter, r *http.Request) {
	var req dtos.InternalPaymentRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, apierror.BadRequest(constants.ErrInvalidRequestBody+err.Error()))
		return
	}

	if errors := req.Validate(); len(errors) > 0 {
		writeError(w, apierror.BadRequestWithDetails(constants.ErrValidationFailed, errors))
		return
	}

	fromAccountID, _ := uuid.Parse(req.FromAccountID)
	toAccountID, _ := uuid.Parse(req.ToAccountID)

	result, err := h.paymentService.ProcessInternalPayment(r.Context(), service.InternalPaymentRequest{
		IdempotencyKey: req.IdempotencyKey,
		FromAccountID:  fromAccountID,
		ToAccountID:    toAccountID,
		Amount:         req.Amount,
		Currency:       req.Currency,
		Reference:      req.Reference,
		Description:    req.Description,
	})

	if err != nil {
		handlePaymentError(w, err)
		return
	}

	response := transactionToResponse(result.Transaction)

	status := http.StatusCreated
	if result.IsIdempotent {
		status = http.StatusOK
	}

	w.WriteHeader(status)
	json.NewEncoder(w).Encode(response)
}

func (h *PaymentHandler) ProcessExternalPayment(w http.ResponseWriter, r *http.Request) {
	var req dtos.ExternalPaymentRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, apierror.BadRequest(constants.ErrInvalidRequestBody+err.Error()))
		return
	}

	if errors := req.Validate(); len(errors) > 0 {
		writeError(w, apierror.BadRequestWithDetails(constants.ErrValidationFailed, errors))
		return
	}

	fromAccountID, _ := uuid.Parse(req.FromAccountID)
	toAccountID, _ := uuid.Parse(req.ToAccountID)

	result, err := h.paymentService.ProcessExternalPayment(r.Context(), service.ExternalPaymentRequest{
		IdempotencyKey: req.IdempotencyKey,
		FromAccountID:  fromAccountID,
		ToAccountID:    toAccountID,
		Amount:         req.Amount,
		Currency:       req.Currency,
		Reference:      req.Reference,
		Description:    req.Description,
	})

	if err != nil {
		handlePaymentError(w, err)
		return
	}

	response := transactionToResponse(result.Transaction)

	status := http.StatusCreated
	if result.IsIdempotent {
		status = http.StatusOK
	}

	w.WriteHeader(status)
	json.NewEncoder(w).Encode(response)
}

func (h *PaymentHandler) GetTransaction(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		writeError(w, apierror.BadRequest(constants.ErrInvalidTransactionID))
		return
	}

	txn, err := h.paymentService.GetTransaction(r.Context(), id)
	if err != nil {
		writeError(w, apierror.InternalError(err.Error()))
		return
	}
	if txn == nil {
		writeError(w, apierror.NotFound(constants.ErrTransactionNotFound))
		return
	}

	response := transactionToResponse(txn)
	json.NewEncoder(w).Encode(response)
}

func (h *PaymentHandler) GetTransactionLedger(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		writeError(w, apierror.BadRequest(constants.ErrInvalidTransactionID))
		return
	}

	entries, err := h.paymentService.GetLedgerEntries(r.Context(), id)
	if err != nil {
		writeError(w, apierror.InternalError(err.Error()))
		return
	}

	response := make([]dtos.LedgerEntryResponse, len(entries))
	for i, entry := range entries {
		response[i] = ledgerEntryToResponse(entry)
	}

	json.NewEncoder(w).Encode(response)
}

func (h *PaymentHandler) GetExchangeRates(w http.ResponseWriter, r *http.Request) {
	rates, err := h.currencyService.GetAllExchangeRates(r.Context())
	if err != nil {
		writeError(w, apierror.InternalError(err.Error()))
		return
	}

	response := make([]dtos.ExchangeRateResponse, len(rates))
	for i, rate := range rates {
		response[i] = dtos.ExchangeRateResponse{
			FromCurrency: string(rate.FromCurrency),
			ToCurrency:   string(rate.ToCurrency),
			Rate:         rate.Rate.String(),
			EffectiveAt:  rate.EffectiveAt,
			Source:       rate.Source,
		}
	}

	json.NewEncoder(w).Encode(response)
}

func (h *PaymentHandler) GetCurrencies(w http.ResponseWriter, r *http.Request) {
	currencies := h.currencyService.GetSupportedCurrencies()

	response := make([]dtos.CurrencyInfoResponse, len(currencies))
	for i, c := range currencies {
		response[i] = dtos.CurrencyInfoResponse{
			Code:          string(c.Code),
			Name:          c.Name,
			Symbol:        c.Symbol,
			DecimalPlaces: c.DecimalPlaces,
		}
	}

	json.NewEncoder(w).Encode(response)
}

func transactionToResponse(txn *domain.Transaction) dtos.TransactionResponse {
	return dtos.TransactionResponse{
		ID:                txn.ID,
		IdempotencyKey:    txn.IdempotencyKey,
		TransactionType:   string(txn.TransactionType),
		Status:            string(txn.Status),
		FromAccountID:     txn.FromAccountID,
		ToAccountID:       txn.ToAccountID,
		Amount:            txn.Amount.Amount().String(),
		Currency:          string(txn.Currency),
		ExchangeRate:      txn.ExchangeRate.String(),
		ConvertedAmount:   txn.ConvertedAmount.Amount().String(),
		ConvertedCurrency: string(txn.ConvertedCurrency),
		Reference:         txn.Reference,
		Description:       txn.Description,
		Metadata:          txn.Metadata,
		FailureReason:     txn.FailureReason,
		CreatedAt:         txn.CreatedAt,
		CompletedAt:       txn.CompletedAt,
	}
}

func ledgerEntryToResponse(entry *domain.LedgerEntry) dtos.LedgerEntryResponse {
	return dtos.LedgerEntryResponse{
		ID:            entry.ID,
		TransactionID: entry.TransactionID,
		AccountID:     entry.AccountID,
		EntryType:     string(entry.EntryType),
		Amount:        entry.Amount.Amount().String(),
		Currency:      string(entry.Amount.Currency()),
		BalanceAfter:  entry.BalanceAfter.Amount().String(),
		Description:   entry.Description,
		CreatedAt:     entry.CreatedAt,
	}
}

func handlePaymentError(w http.ResponseWriter, err error) {
	errMsg := err.Error()

	switch {
	case strings.Contains(errMsg, "insufficient balance"):
		writeError(w, apierror.InsufficientFunds(errMsg))
	case strings.Contains(errMsg, "account is not active"):
		writeError(w, apierror.AccountNotActive(errMsg))
	case strings.Contains(errMsg, "idempotency key reused"):
		writeError(w, apierror.IdempotencyConflict(errMsg))
	case strings.Contains(errMsg, "invalid currency"):
		writeError(w, apierror.InvalidCurrency(errMsg))
	case strings.Contains(errMsg, "not found"):
		writeError(w, apierror.NotFound(errMsg))
	case strings.Contains(errMsg, "invalid amount"):
		writeError(w, apierror.BadRequest(errMsg))
	default:
		writeError(w, apierror.InternalError(errMsg))
	}
}

func writeError(w http.ResponseWriter, err *apierror.Error) {
	w.WriteHeader(err.StatusCode)
	json.NewEncoder(w).Encode(err)
}

func getPagination(r *http.Request) (limit, offset int) {
	limit = 20
	offset = 0

	if l := r.URL.Query().Get("limit"); l != "" {
		if parsed, err := strconv.Atoi(l); err == nil && parsed > 0 && parsed <= 100 {
			limit = parsed
		}
	}

	if o := r.URL.Query().Get("offset"); o != "" {
		if parsed, err := strconv.Atoi(o); err == nil && parsed >= 0 {
			offset = parsed
		}
	}

	return limit, offset
}
