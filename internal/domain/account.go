package domain

import (
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"
)

type AccountType string

const (
	AccountTypeChecking AccountType = "checking"
	AccountTypeSavings  AccountType = "savings"
	AccountTypeExternal AccountType = "external"
)

type AccountStatus string

const (
	AccountStatusActive AccountStatus = "active"
	AccountStatusFrozen AccountStatus = "frozen"
	AccountStatusClosed AccountStatus = "closed"
)

const (
	ErrAccountNotActive     = "account is not active: %s"
	ErrCurrencyMismatch     = "currency mismatch: account is %s, amount is %s"
	ErrPositiveDebitAmount  = "debit amount must be positive"
	ErrPositiveCreditAmount = "credit amount must be positive"
	ErrInsufficientBalance  = "insufficient balance: have %s, need %s"
	ErrCannotFreezeClosed   = "cannot freeze a closed account"
	ErrAccountNotFrozen     = "account is not frozen"
	ErrCannotCloseNonZero   = "cannot close account with non-zero balance: %s"
)

type Account struct {
	ID                    uuid.UUID
	UserID                *uuid.UUID
	AccountNumber         string
	Currency              Currency
	Balance               Money
	AccountType           AccountType
	IsExternal            bool
	ExternalBankCode      string
	ExternalAccountNumber string
	ExternalAccountName   string
	Status                AccountStatus
	Version               int
	CreatedAt             time.Time
	UpdatedAt             time.Time
}

func NewAccount(userID uuid.UUID, accountNumber string, currency Currency, accountType AccountType) (*Account, error) {
	if !currency.IsValid() {
		return nil, fmt.Errorf("invalid currency: %s", currency)
	}

	balance, _ := NewMoney(decimal.Zero, currency)

	return &Account{
		ID:            uuid.New(),
		UserID:        &userID,
		AccountNumber: accountNumber,
		Currency:      currency,
		Balance:       balance,
		AccountType:   accountType,
		IsExternal:    false,
		Status:        AccountStatusActive,
		Version:       1,
		CreatedAt:     time.Now().UTC(),
		UpdatedAt:     time.Now().UTC(),
	}, nil
}

func NewExternalAccount(accountNumber string, currency Currency, bankCode, extAccountNumber, extAccountName string) (*Account, error) {
	if !currency.IsValid() {
		return nil, fmt.Errorf("invalid currency: %s", currency)
	}

	balance, _ := NewMoney(decimal.Zero, currency)

	return &Account{
		ID:                    uuid.New(),
		UserID:                nil,
		AccountNumber:         accountNumber,
		Currency:              currency,
		Balance:               balance,
		AccountType:           AccountTypeExternal,
		IsExternal:            true,
		ExternalBankCode:      bankCode,
		ExternalAccountNumber: extAccountNumber,
		ExternalAccountName:   extAccountName,
		Status:                AccountStatusActive,
		Version:               1,
		CreatedAt:             time.Now().UTC(),
		UpdatedAt:             time.Now().UTC(),
	}, nil
}

func (a *Account) CanDebit(amount Money) error {
	if a.Status != AccountStatusActive {
		return fmt.Errorf(ErrAccountNotActive, a.Status)
	}

	if a.Currency != amount.Currency() {
		return fmt.Errorf(ErrCurrencyMismatch, a.Currency, amount.Currency())
	}

	if amount.IsNegative() || amount.IsZero() {
		return fmt.Errorf(ErrPositiveDebitAmount)
	}

	sufficient, err := a.Balance.GreaterThanOrEqual(amount)
	if err != nil {
		return err
	}
	if !sufficient {
		return fmt.Errorf(ErrInsufficientBalance, a.Balance.String(), amount.String())
	}

	return nil
}

func (a *Account) CanCredit(amount Money) error {
	if a.Status != AccountStatusActive {
		return fmt.Errorf(ErrAccountNotActive, a.Status)
	}

	if a.Currency != amount.Currency() {
		return fmt.Errorf(ErrCurrencyMismatch, a.Currency, amount.Currency())
	}

	if amount.IsNegative() || amount.IsZero() {
		return fmt.Errorf(ErrPositiveCreditAmount)
	}

	return nil
}

func (a *Account) Debit(amount Money) (*Account, error) {
	if err := a.CanDebit(amount); err != nil {
		return nil, err
	}

	newBalance, err := a.Balance.Subtract(amount)
	if err != nil {
		return nil, err
	}

	updated := *a
	updated.Balance = newBalance
	updated.UpdatedAt = time.Now().UTC()
	updated.Version++

	return &updated, nil
}

func (a *Account) Credit(amount Money) (*Account, error) {
	if err := a.CanCredit(amount); err != nil {
		return nil, err
	}

	newBalance, err := a.Balance.Add(amount)
	if err != nil {
		return nil, err
	}

	updated := *a
	updated.Balance = newBalance
	updated.UpdatedAt = time.Now().UTC()
	updated.Version++

	return &updated, nil
}

func (a *Account) Freeze() (*Account, error) {
	if a.Status == AccountStatusClosed {
		return nil, fmt.Errorf(ErrCannotFreezeClosed)
	}

	updated := *a
	updated.Status = AccountStatusFrozen
	updated.UpdatedAt = time.Now().UTC()
	updated.Version++

	return &updated, nil
}

func (a *Account) Unfreeze() (*Account, error) {
	if a.Status != AccountStatusFrozen {
		return nil, fmt.Errorf(ErrAccountNotFrozen)
	}

	updated := *a
	updated.Status = AccountStatusActive
	updated.UpdatedAt = time.Now().UTC()
	updated.Version++

	return &updated, nil
}

func (a *Account) Close() (*Account, error) {
	if !a.Balance.IsZero() {
		return nil, fmt.Errorf(ErrCannotCloseNonZero, a.Balance.String())
	}

	updated := *a
	updated.Status = AccountStatusClosed
	updated.UpdatedAt = time.Now().UTC()
	updated.Version++

	return &updated, nil
}
