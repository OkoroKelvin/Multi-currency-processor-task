package service

import (
	"github.com/google/uuid"

	"github.com/user/multi-currency-processor/internal/domain"
)

type InternalPaymentRequest struct {
	IdempotencyKey string
	FromAccountID  uuid.UUID
	ToAccountID    uuid.UUID
	Amount         string
	Currency       string
	Reference      string
	Description    string
}

type ExternalPaymentRequest struct {
	IdempotencyKey string
	FromAccountID  uuid.UUID
	ToAccountID    uuid.UUID
	Amount         string
	Currency       string
	Reference      string
	Description    string
}

type PaymentResult struct {
	Transaction  *domain.Transaction
	IsIdempotent bool
}

type parsedInternalRequest struct {
	original InternalPaymentRequest
	currency domain.Currency
	amount   domain.Money
}
