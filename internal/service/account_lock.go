package service

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/google/uuid"

	"github.com/user/multi-currency-processor/internal/domain"
	"github.com/user/multi-currency-processor/internal/repository"
)

const (
	errFailedToLockAccount = "failed to lock account %s: %w"
	errAccountNotFoundLock = "account not found: %s"
)

type AccountLockService struct {
	accountRepo repository.AccountRepository
}

func NewAccountLockService(accountRepo repository.AccountRepository) *AccountLockService {
	return &AccountLockService{
		accountRepo: accountRepo,
	}
}

type LockedAccountPair struct {
	From *domain.Account
	To   *domain.Account
}

func (s *AccountLockService) LockAccountsForTransfer(
	ctx context.Context,
	tx *sql.Tx,
	fromID, toID uuid.UUID,
) (*LockedAccountPair, error) {
	var firstID, secondID uuid.UUID
	if fromID.String() < toID.String() {
		firstID, secondID = fromID, toID
	} else {
		firstID, secondID = toID, fromID
	}

	first, err := s.accountRepo.GetByIDForUpdate(ctx, tx, firstID)
	if err != nil {
		return nil, fmt.Errorf(errFailedToLockAccount, firstID, err)
	}
	if first == nil {
		return nil, fmt.Errorf(errAccountNotFoundLock, firstID)
	}

	second, err := s.accountRepo.GetByIDForUpdate(ctx, tx, secondID)
	if err != nil {
		return nil, fmt.Errorf(errFailedToLockAccount, secondID, err)
	}
	if second == nil {
		return nil, fmt.Errorf(errAccountNotFoundLock, secondID)
	}

	var from, to *domain.Account
	if firstID == fromID {
		from, to = first, second
	} else {
		from, to = second, first
	}

	return &LockedAccountPair{From: from, To: to}, nil
}

func (s *AccountLockService) LockSingleAccount(
	ctx context.Context,
	tx *sql.Tx,
	accountID uuid.UUID,
) (*domain.Account, error) {
	account, err := s.accountRepo.GetByIDForUpdate(ctx, tx, accountID)
	if err != nil {
		return nil, fmt.Errorf(errFailedToLockAccount, accountID, err)
	}
	if account == nil {
		return nil, fmt.Errorf(errAccountNotFoundLock, accountID)
	}
	return account, nil
}
