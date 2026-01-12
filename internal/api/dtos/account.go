package dtos

import (
	"time"

	"github.com/user/multi-currency-processor/internal/constants"

	"github.com/google/uuid"
)

type CreateAccountRequest struct {
	UserID         string `json:"user_id"`
	AccountNumber  string `json:"account_number"`
	Currency       string `json:"currency"`
	AccountType    string `json:"account_type"`
	InitialBalance string `json:"initial_balance,omitempty"`
}

func (r *CreateAccountRequest) Validate() map[string]string {
	errors := make(map[string]string)

	if r.UserID == "" {
		errors["user_id"] = constants.ErrUserIDRequired
	} else if _, err := uuid.Parse(r.UserID); err != nil {
		errors["user_id"] = constants.ErrUserIDUUID
	}
	if r.AccountNumber == "" {
		errors["account_number"] = constants.ErrAccountNumberRequired
	}
	if r.Currency == "" {
		errors["currency"] = constants.ErrCurrencyRequired
	}
	if r.AccountType == "" {
		errors["account_type"] = constants.ErrAccountTypeRequired
	}

	return errors
}

type CreateExternalAccountRequest struct {
	AccountNumber         string `json:"account_number"`
	Currency              string `json:"currency"`
	ExternalBankCode      string `json:"external_bank_code"`
	ExternalAccountNumber string `json:"external_account_number"`
	ExternalAccountName   string `json:"external_account_name"`
}

func (r *CreateExternalAccountRequest) Validate() map[string]string {
	errors := make(map[string]string)

	if r.AccountNumber == "" {
		errors["account_number"] = constants.ErrAccountNumberRequired
	}
	if r.Currency == "" {
		errors["currency"] = constants.ErrCurrencyRequired
	}
	if r.ExternalBankCode == "" {
		errors["external_bank_code"] = constants.ErrExternalBankCodeRequired
	}
	if r.ExternalAccountNumber == "" {
		errors["external_account_number"] = constants.ErrExternalAccNumberRequired
	}
	if r.ExternalAccountName == "" {
		errors["external_account_name"] = constants.ErrExternalAccNameRequired
	}

	return errors
}

type AccountResponse struct {
	ID                    uuid.UUID  `json:"id"`
	UserID                *uuid.UUID `json:"user_id,omitempty"`
	AccountNumber         string     `json:"account_number"`
	Currency              string     `json:"currency"`
	Balance               string     `json:"balance"`
	AccountType           string     `json:"account_type"`
	IsExternal            bool       `json:"is_external"`
	ExternalBankCode      string     `json:"external_bank_code,omitempty"`
	ExternalAccountNumber string     `json:"external_account_number,omitempty"`
	ExternalAccountName   string     `json:"external_account_name,omitempty"`
	Status                string     `json:"status"`
	CreatedAt             time.Time  `json:"created_at"`
	UpdatedAt             time.Time  `json:"updated_at"`
}

type BalanceResponse struct {
	AccountID uuid.UUID `json:"account_id"`
	Balance   string    `json:"balance"`
	Currency  string    `json:"currency"`
	AsOf      time.Time `json:"as_of"`
}

type LedgerEntryResponse struct {
	ID            uuid.UUID `json:"id"`
	TransactionID uuid.UUID `json:"transaction_id"`
	AccountID     uuid.UUID `json:"account_id"`
	EntryType     string    `json:"entry_type"`
	Amount        string    `json:"amount"`
	Currency      string    `json:"currency"`
	BalanceAfter  string    `json:"balance_after"`
	Description   string    `json:"description,omitempty"`
	CreatedAt     time.Time `json:"created_at"`
}
