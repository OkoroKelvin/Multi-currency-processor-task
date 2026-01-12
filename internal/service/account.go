package service

import (
	"context"
	"fmt"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"

	"github.com/user/multi-currency-processor/internal/constants"
	"github.com/user/multi-currency-processor/internal/domain"
	"github.com/user/multi-currency-processor/internal/repository"
)

type AccountService struct {
	accountRepo repository.AccountRepository
	userRepo    repository.UserRepository
	ledgerRepo  repository.LedgerRepository
}

func NewAccountService(
	accountRepo repository.AccountRepository,
	userRepo repository.UserRepository,
	ledgerRepo repository.LedgerRepository,
) *AccountService {
	return &AccountService{
		accountRepo: accountRepo,
		userRepo:    userRepo,
		ledgerRepo:  ledgerRepo,
	}
}

type CreateAccountRequest struct {
	UserID         uuid.UUID
	AccountNumber  string
	Currency       string
	AccountType    string
	InitialBalance string
}

type CreateExternalAccountRequest struct {
	AccountNumber         string
	Currency              string
	ExternalBankCode      string
	ExternalAccountNumber string
	ExternalAccountName   string
}

func (s *AccountService) CreateAccount(ctx context.Context, req CreateAccountRequest) (*domain.Account, error) {
	user, err := s.userRepo.GetByID(ctx, req.UserID)
	if err != nil {
		return nil, fmt.Errorf("failed to get user: %w", err)
	}
	if user == nil {
		return nil, fmt.Errorf(constants.ErrUserNotFound, req.UserID)
	}

	currency, err := domain.ParseCurrency(req.Currency)
	if err != nil {
		return nil, err
	}

	accountType := domain.AccountType(req.AccountType)
	if accountType != domain.AccountTypeChecking && accountType != domain.AccountTypeSavings {
		return nil, fmt.Errorf("invalid account type: %s", req.AccountType)
	}

	account, err := domain.NewAccount(req.UserID, req.AccountNumber, currency, accountType)
	if err != nil {
		return nil, fmt.Errorf("failed to create account: %w", err)
	}

	if req.InitialBalance != "" {
		balance, err := decimal.NewFromString(req.InitialBalance)
		if err != nil {
			return nil, fmt.Errorf("invalid initial balance: %w", err)
		}
		if balance.IsNegative() {
			return nil, fmt.Errorf("initial balance cannot be negative")
		}
		money, _ := domain.NewMoney(balance, currency)
		account.Balance = money
	}

	if err := s.accountRepo.Create(ctx, account); err != nil {
		return nil, fmt.Errorf("failed to save account: %w", err)
	}

	return account, nil
}

func (s *AccountService) CreateExternalAccount(ctx context.Context, req CreateExternalAccountRequest) (*domain.Account, error) {
	currency, err := domain.ParseCurrency(req.Currency)
	if err != nil {
		return nil, err
	}

	account, err := domain.NewExternalAccount(
		req.AccountNumber,
		currency,
		req.ExternalBankCode,
		req.ExternalAccountNumber,
		req.ExternalAccountName,
	)
	if err != nil {
		return nil, fmt.Errorf("failed to create external account: %w", err)
	}

	if err := s.accountRepo.Create(ctx, account); err != nil {
		return nil, fmt.Errorf("failed to save account: %w", err)
	}

	return account, nil
}

func (s *AccountService) GetAccount(ctx context.Context, id uuid.UUID) (*domain.Account, error) {
	account, err := s.accountRepo.GetByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf(constants.ErrFailedToGetAccount, err)
	}
	if account == nil {
		return nil, fmt.Errorf(constants.ErrAccountNotFound, id)
	}
	return account, nil
}

func (s *AccountService) GetAccountsByUser(ctx context.Context, userID uuid.UUID) ([]*domain.Account, error) {
	return s.accountRepo.GetByUserID(ctx, userID)
}

func (s *AccountService) GetAccountBalance(ctx context.Context, id uuid.UUID) (*domain.Money, error) {
	account, err := s.accountRepo.GetByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf(constants.ErrFailedToGetAccount, err)
	}
	if account == nil {
		return nil, fmt.Errorf(constants.ErrAccountNotFound, id)
	}
	return &account.Balance, nil
}

func (s *AccountService) GetAccountLedger(ctx context.Context, accountID uuid.UUID, limit, offset int) ([]*domain.LedgerEntry, error) {
	return s.ledgerRepo.GetByAccountID(ctx, accountID, limit, offset)
}

func (s *AccountService) ListAccounts(ctx context.Context, limit, offset int) ([]*domain.Account, error) {
	return s.accountRepo.List(ctx, limit, offset)
}

func (s *AccountService) FreezeAccount(ctx context.Context, id uuid.UUID) (*domain.Account, error) {
	account, err := s.accountRepo.GetByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf(constants.ErrFailedToGetAccount, err)
	}
	if account == nil {
		return nil, fmt.Errorf(constants.ErrAccountNotFound, id)
	}

	frozen, err := account.Freeze()
	if err != nil {
		return nil, err
	}

	if err := s.accountRepo.Update(ctx, frozen); err != nil {
		return nil, fmt.Errorf("failed to update account: %w", err)
	}

	return frozen, nil
}

func (s *AccountService) UnfreezeAccount(ctx context.Context, id uuid.UUID) (*domain.Account, error) {
	account, err := s.accountRepo.GetByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf(constants.ErrFailedToGetAccount, err)
	}
	if account == nil {
		return nil, fmt.Errorf(constants.ErrAccountNotFound, id)
	}

	unfrozen, err := account.Unfreeze()
	if err != nil {
		return nil, err
	}

	if err := s.accountRepo.Update(ctx, unfrozen); err != nil {
		return nil, fmt.Errorf("failed to update account: %w", err)
	}

	return unfrozen, nil
}
