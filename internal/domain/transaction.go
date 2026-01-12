package domain

import (
	"encoding/json"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"
)

type TransactionType string

const (
	TransactionTypeInternalTransfer TransactionType = "internal_transfer"
	TransactionTypeExternalTransfer TransactionType = "external_transfer"
	TransactionTypeDeposit          TransactionType = "deposit"
	TransactionTypeWithdrawal       TransactionType = "withdrawal"
)

type TransactionStatus string

const (
	TransactionStatusPending    TransactionStatus = "pending"
	TransactionStatusProcessing TransactionStatus = "processing"
	TransactionStatusCompleted  TransactionStatus = "completed"
	TransactionStatusFailed     TransactionStatus = "failed"
	TransactionStatusReversed   TransactionStatus = "reversed"
)

const (
	ErrIdempotencyKeyRequired = "idempotency key is required"
	ErrAccountRequired        = "at least one account is required"
	ErrPositiveAmount         = "amount must be positive"
	ErrCannotMarkProcessing   = "cannot mark %s transaction as processing"
	ErrCannotComplete         = "cannot complete %s transaction"
	ErrCannotFail             = "cannot fail %s transaction"
	ErrCannotReverse          = "can only reverse completed transactions"
	ErrPositiveLedgerAmount   = "ledger entry amount must be positive"
)

type Transaction struct {
	ID              uuid.UUID
	IdempotencyKey  string
	TransactionType TransactionType
	Status          TransactionStatus

	FromAccountID *uuid.UUID
	ToAccountID   *uuid.UUID

	Amount   Money
	Currency Currency

	ExchangeRate      decimal.Decimal
	ConvertedAmount   Money
	ConvertedCurrency Currency

	Reference     string
	Description   string
	Metadata      map[string]interface{}
	FailureReason string

	CreatedAt   time.Time
	CompletedAt *time.Time
}

type NewTransactionParams struct {
	IdempotencyKey  string
	TransactionType TransactionType
	FromAccountID   *uuid.UUID
	ToAccountID     *uuid.UUID
	Amount          Money
	ExchangeRate    decimal.Decimal
	ConvertedAmount Money
	Reference       string
	Description     string
}

func NewTransaction(params NewTransactionParams) (*Transaction, error) {
	if params.IdempotencyKey == "" {
		return nil, fmt.Errorf(ErrIdempotencyKeyRequired)
	}

	if params.FromAccountID == nil && params.ToAccountID == nil {
		return nil, fmt.Errorf(ErrAccountRequired)
	}

	if params.Amount.IsNegative() || params.Amount.IsZero() {
		return nil, fmt.Errorf(ErrPositiveAmount)
	}

	return &Transaction{
		ID:                uuid.New(),
		IdempotencyKey:    params.IdempotencyKey,
		TransactionType:   params.TransactionType,
		Status:            TransactionStatusPending,
		FromAccountID:     params.FromAccountID,
		ToAccountID:       params.ToAccountID,
		Amount:            params.Amount,
		Currency:          params.Amount.Currency(),
		ExchangeRate:      params.ExchangeRate,
		ConvertedAmount:   params.ConvertedAmount,
		ConvertedCurrency: params.ConvertedAmount.Currency(),
		Reference:         params.Reference,
		Description:       params.Description,
		Metadata:          make(map[string]interface{}),
		CreatedAt:         time.Now().UTC(),
	}, nil
}

func (t *Transaction) MarkProcessing() (*Transaction, error) {
	if t.Status != TransactionStatusPending {
		return nil, fmt.Errorf(ErrCannotMarkProcessing, t.Status)
	}

	updated := *t
	updated.Status = TransactionStatusProcessing
	return &updated, nil
}

func (t *Transaction) Complete() (*Transaction, error) {
	if t.Status != TransactionStatusPending && t.Status != TransactionStatusProcessing {
		return nil, fmt.Errorf(ErrCannotComplete, t.Status)
	}

	now := time.Now().UTC()
	updated := *t
	updated.Status = TransactionStatusCompleted
	updated.CompletedAt = &now
	return &updated, nil
}

func (t *Transaction) Fail(reason string) (*Transaction, error) {
	if t.Status == TransactionStatusCompleted || t.Status == TransactionStatusReversed {
		return nil, fmt.Errorf(ErrCannotFail, t.Status)
	}

	now := time.Now().UTC()
	updated := *t
	updated.Status = TransactionStatusFailed
	updated.FailureReason = reason
	updated.CompletedAt = &now
	return &updated, nil
}

func (t *Transaction) Reverse() (*Transaction, error) {
	if t.Status != TransactionStatusCompleted {
		return nil, fmt.Errorf(ErrCannotReverse)
	}

	now := time.Now().UTC()
	updated := *t
	updated.Status = TransactionStatusReversed
	updated.CompletedAt = &now
	return &updated, nil
}

func (t *Transaction) IsCrossCurrency() bool {
	return t.Currency != t.ConvertedCurrency
}

func (t *Transaction) AddMetadata(key string, value interface{}) {
	if t.Metadata == nil {
		t.Metadata = make(map[string]interface{})
	}
	t.Metadata[key] = value
}

func (t *Transaction) MetadataJSON() (string, error) {
	if t.Metadata == nil {
		return "{}", nil
	}
	data, err := json.Marshal(t.Metadata)
	if err != nil {
		return "", err
	}
	return string(data), nil
}

type EntryType string

const (
	EntryTypeDebit  EntryType = "debit"
	EntryTypeCredit EntryType = "credit"
)

type LedgerEntry struct {
	ID            uuid.UUID
	TransactionID uuid.UUID
	AccountID     uuid.UUID
	EntryType     EntryType
	Amount        Money
	BalanceAfter  Money
	Description   string
	CreatedAt     time.Time
}

func NewLedgerEntry(
	transactionID, accountID uuid.UUID,
	entryType EntryType,
	amount, balanceAfter Money,
	description string,
) (*LedgerEntry, error) {
	if amount.IsNegative() || amount.IsZero() {
		return nil, fmt.Errorf(ErrPositiveLedgerAmount)
	}

	return &LedgerEntry{
		ID:            uuid.New(),
		TransactionID: transactionID,
		AccountID:     accountID,
		EntryType:     entryType,
		Amount:        amount,
		BalanceAfter:  balanceAfter,
		Description:   description,
		CreatedAt:     time.Now().UTC(),
	}, nil
}

func (e *LedgerEntry) IsDebit() bool {
	return e.EntryType == EntryTypeDebit
}

func (e *LedgerEntry) IsCredit() bool {
	return e.EntryType == EntryTypeCredit
}
