package handler

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"

	"github.com/user/multi-currency-processor/internal/api/dtos"
	"github.com/user/multi-currency-processor/internal/constants"
	"github.com/user/multi-currency-processor/internal/domain"
	"github.com/user/multi-currency-processor/internal/service"
	"github.com/user/multi-currency-processor/pkg/apierror"
)

type AccountHandler struct {
	accountService *service.AccountService
	paymentService *service.PaymentService
}

func NewAccountHandler(accountService *service.AccountService, paymentService *service.PaymentService) *AccountHandler {
	return &AccountHandler{
		accountService: accountService,
		paymentService: paymentService,
	}
}

func (h *AccountHandler) CreateAccount(w http.ResponseWriter, r *http.Request) {
	var req dtos.CreateAccountRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, apierror.BadRequest(constants.ErrInvalidRequestBody+err.Error()))
		return
	}

	if errors := req.Validate(); len(errors) > 0 {
		writeError(w, apierror.BadRequestWithDetails(constants.ErrValidationFailed, errors))
		return
	}

	userID, _ := uuid.Parse(req.UserID)

	account, err := h.accountService.CreateAccount(r.Context(), service.CreateAccountRequest{
		UserID:         userID,
		AccountNumber:  req.AccountNumber,
		Currency:       req.Currency,
		AccountType:    req.AccountType,
		InitialBalance: req.InitialBalance,
	})

	if err != nil {
		writeError(w, apierror.FromError(err))
		return
	}

	response := accountToResponse(account)
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(response)
}

func (h *AccountHandler) CreateExternalAccount(w http.ResponseWriter, r *http.Request) {
	var req dtos.CreateExternalAccountRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, apierror.BadRequest(constants.ErrInvalidRequestBody+err.Error()))
		return
	}

	if errors := req.Validate(); len(errors) > 0 {
		writeError(w, apierror.BadRequestWithDetails(constants.ErrValidationFailed, errors))
		return
	}

	account, err := h.accountService.CreateExternalAccount(r.Context(), service.CreateExternalAccountRequest{
		AccountNumber:         req.AccountNumber,
		Currency:              req.Currency,
		ExternalBankCode:      req.ExternalBankCode,
		ExternalAccountNumber: req.ExternalAccountNumber,
		ExternalAccountName:   req.ExternalAccountName,
	})

	if err != nil {
		writeError(w, apierror.FromError(err))
		return
	}

	response := accountToResponse(account)
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(response)
}

func (h *AccountHandler) GetAccount(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		writeError(w, apierror.BadRequest(constants.ErrInvalidAccountID))
		return
	}

	account, err := h.accountService.GetAccount(r.Context(), id)
	if err != nil {
		writeError(w, apierror.NotFound(constants.ErrAccountNotFound))
		return
	}

	response := accountToResponse(account)
	json.NewEncoder(w).Encode(response)
}

func (h *AccountHandler) GetAccountBalance(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		writeError(w, apierror.BadRequest(constants.ErrInvalidAccountID))
		return
	}

	balance, err := h.accountService.GetAccountBalance(r.Context(), id)
	if err != nil {
		writeError(w, apierror.NotFound(constants.ErrAccountNotFound))
		return
	}

	response := dtos.BalanceResponse{
		AccountID: id,
		Balance:   balance.Amount().String(),
		Currency:  string(balance.Currency()),
		AsOf:      time.Now().UTC(),
	}

	json.NewEncoder(w).Encode(response)
}

func (h *AccountHandler) GetAccountTransactions(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		writeError(w, apierror.BadRequest(constants.ErrInvalidAccountID))
		return
	}

	limit, offset := getPagination(r)

	transactions, err := h.paymentService.GetTransactionsByAccount(r.Context(), id, limit, offset)
	if err != nil {
		writeError(w, apierror.InternalError(err.Error()))
		return
	}

	response := make([]dtos.TransactionResponse, len(transactions))
	for i, txn := range transactions {
		response[i] = transactionToResponse(txn)
	}

	paginatedResponse := dtos.PaginatedResponse{
		Data: response,
		Pagination: dtos.Pagination{
			Limit:   limit,
			Offset:  offset,
			HasMore: len(transactions) == limit,
		},
	}

	json.NewEncoder(w).Encode(paginatedResponse)
}

func (h *AccountHandler) GetAccountLedger(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		writeError(w, apierror.BadRequest(constants.ErrInvalidAccountID))
		return
	}

	limit, offset := getPagination(r)

	entries, err := h.accountService.GetAccountLedger(r.Context(), id, limit, offset)
	if err != nil {
		writeError(w, apierror.InternalError(err.Error()))
		return
	}

	response := make([]dtos.LedgerEntryResponse, len(entries))
	for i, entry := range entries {
		response[i] = ledgerEntryToResponse(entry)
	}

	paginatedResponse := dtos.PaginatedResponse{
		Data: response,
		Pagination: dtos.Pagination{
			Limit:   limit,
			Offset:  offset,
			HasMore: len(entries) == limit,
		},
	}

	json.NewEncoder(w).Encode(paginatedResponse)
}

func (h *AccountHandler) ListAccounts(w http.ResponseWriter, r *http.Request) {
	limit, offset := getPagination(r)

	accounts, err := h.accountService.ListAccounts(r.Context(), limit, offset)
	if err != nil {
		writeError(w, apierror.InternalError(err.Error()))
		return
	}

	response := make([]dtos.AccountResponse, len(accounts))
	for i, account := range accounts {
		response[i] = accountToResponse(account)
	}

	paginatedResponse := dtos.PaginatedResponse{
		Data: response,
		Pagination: dtos.Pagination{
			Limit:   limit,
			Offset:  offset,
			HasMore: len(accounts) == limit,
		},
	}

	json.NewEncoder(w).Encode(paginatedResponse)
}

func (h *AccountHandler) FreezeAccount(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		writeError(w, apierror.BadRequest(constants.ErrInvalidAccountID))
		return
	}

	account, err := h.accountService.FreezeAccount(r.Context(), id)
	if err != nil {
		writeError(w, apierror.FromError(err))
		return
	}

	response := accountToResponse(account)
	json.NewEncoder(w).Encode(response)
}

func (h *AccountHandler) UnfreezeAccount(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		writeError(w, apierror.BadRequest(constants.ErrInvalidAccountID))
		return
	}

	account, err := h.accountService.UnfreezeAccount(r.Context(), id)
	if err != nil {
		writeError(w, apierror.FromError(err))
		return
	}

	response := accountToResponse(account)
	json.NewEncoder(w).Encode(response)
}

func accountToResponse(account *domain.Account) dtos.AccountResponse {
	return dtos.AccountResponse{
		ID:                    account.ID,
		UserID:                account.UserID,
		AccountNumber:         account.AccountNumber,
		Currency:              string(account.Currency),
		Balance:               account.Balance.Amount().String(),
		AccountType:           string(account.AccountType),
		IsExternal:            account.IsExternal,
		ExternalBankCode:      account.ExternalBankCode,
		ExternalAccountNumber: account.ExternalAccountNumber,
		ExternalAccountName:   account.ExternalAccountName,
		Status:                string(account.Status),
		CreatedAt:             account.CreatedAt,
		UpdatedAt:             account.UpdatedAt,
	}
}
