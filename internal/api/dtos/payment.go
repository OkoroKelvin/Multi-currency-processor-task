package dtos

import (
	"time"

	"github.com/user/multi-currency-processor/internal/constants"

	"github.com/google/uuid"
)

type InternalPaymentRequest struct {
	IdempotencyKey string `json:"idempotency_key"`
	FromAccountID  string `json:"from_account_id"`
	ToAccountID    string `json:"to_account_id"`
	Amount         string `json:"amount"`
	Currency       string `json:"currency"`
	Reference      string `json:"reference,omitempty"`
	Description    string `json:"description,omitempty"`
}

func (r *InternalPaymentRequest) Validate() map[string]string {
	errors := make(map[string]string)

	if r.IdempotencyKey == "" {
		errors["idempotency_key"] = constants.ErrIdempotencyKeyRequired
	}
	if r.FromAccountID == "" {
		errors["from_account_id"] = constants.ErrFromAccountRequired
	} else if _, err := uuid.Parse(r.FromAccountID); err != nil {
		errors["from_account_id"] = constants.ErrFromAccountUUID
	}
	if r.ToAccountID == "" {
		errors["to_account_id"] = constants.ErrToAccountRequired
	} else if _, err := uuid.Parse(r.ToAccountID); err != nil {
		errors["to_account_id"] = constants.ErrToAccountUUID
	}
	if r.Amount == "" {
		errors["amount"] = constants.ErrAmountRequired
	}
	if r.Currency == "" {
		errors["currency"] = constants.ErrCurrencyRequired
	}

	return errors
}

type ExternalPaymentRequest struct {
	IdempotencyKey string `json:"idempotency_key"`
	FromAccountID  string `json:"from_account_id"`
	ToAccountID    string `json:"to_account_id"`
	Amount         string `json:"amount"`
	Currency       string `json:"currency"`
	Reference      string `json:"reference,omitempty"`
	Description    string `json:"description,omitempty"`
}

func (r *ExternalPaymentRequest) Validate() map[string]string {
	errors := make(map[string]string)

	if r.IdempotencyKey == "" {
		errors["idempotency_key"] = constants.ErrIdempotencyKeyRequired
	}
	if r.FromAccountID == "" {
		errors["from_account_id"] = constants.ErrFromAccountRequired
	} else if _, err := uuid.Parse(r.FromAccountID); err != nil {
		errors["from_account_id"] = constants.ErrFromAccountUUID
	}
	if r.ToAccountID == "" {
		errors["to_account_id"] = constants.ErrToAccountRequired
	} else if _, err := uuid.Parse(r.ToAccountID); err != nil {
		errors["to_account_id"] = constants.ErrToAccountUUID
	}
	if r.Amount == "" {
		errors["amount"] = constants.ErrAmountRequired
	}
	if r.Currency == "" {
		errors["currency"] = constants.ErrCurrencyRequired
	}

	return errors
}

type TransactionResponse struct {
	ID                uuid.UUID              `json:"id"`
	IdempotencyKey    string                 `json:"idempotency_key"`
	TransactionType   string                 `json:"transaction_type"`
	Status            string                 `json:"status"`
	FromAccountID     *uuid.UUID             `json:"from_account_id,omitempty"`
	ToAccountID       *uuid.UUID             `json:"to_account_id,omitempty"`
	Amount            string                 `json:"amount"`
	Currency          string                 `json:"currency"`
	ExchangeRate      string                 `json:"exchange_rate"`
	ConvertedAmount   string                 `json:"converted_amount"`
	ConvertedCurrency string                 `json:"converted_currency"`
	Reference         string                 `json:"reference,omitempty"`
	Description       string                 `json:"description,omitempty"`
	Metadata          map[string]interface{} `json:"metadata,omitempty"`
	FailureReason     string                 `json:"failure_reason,omitempty"`
	CreatedAt         time.Time              `json:"created_at"`
	CompletedAt       *time.Time             `json:"completed_at,omitempty"`
}
