package service

import (
	"context"
	"fmt"

	"github.com/google/uuid"

	"github.com/user/multi-currency-processor/internal/constants"
	"github.com/user/multi-currency-processor/internal/domain"
	"github.com/user/multi-currency-processor/internal/repository"
)

type LedgerService struct {
	ledgerRepo repository.LedgerRepository
}

func NewLedgerService(ledgerRepo repository.LedgerRepository) *LedgerService {
	return &LedgerService{
		ledgerRepo: ledgerRepo,
	}
}

type TransferEntryParams struct {
	TransactionID    uuid.UUID
	FromAccount      *domain.Account
	ToAccount        *domain.Account
	DebitAmount      domain.Money
	CreditAmount     domain.Money
	FromBalanceAfter domain.Money
	ToBalanceAfter   domain.Money
}

type ExternalTransferEntryParams struct {
	TransactionID    uuid.UUID
	FromAccount      *domain.Account
	ToAccount        *domain.Account
	DebitAmount      domain.Money
	CreditAmount     domain.Money
	FromBalanceAfter domain.Money
}

func (s *LedgerService) CreateTransferEntries(
	ctx context.Context,
	tx repository.Tx,
	params TransferEntryParams,
) error {
	debitEntry, err := domain.NewLedgerEntry(
		params.TransactionID,
		params.FromAccount.ID,
		domain.EntryTypeDebit,
		params.DebitAmount,
		params.FromBalanceAfter,
		fmt.Sprintf("Transfer to %s", params.ToAccount.AccountNumber),
	)
	if err != nil {
		return fmt.Errorf(constants.ErrFailedToCreateDebit, err)
	}
	if err := s.ledgerRepo.Create(ctx, tx, debitEntry); err != nil {
		return fmt.Errorf(constants.ErrFailedToSaveDebit, err)
	}

	creditEntry, err := domain.NewLedgerEntry(
		params.TransactionID,
		params.ToAccount.ID,
		domain.EntryTypeCredit,
		params.CreditAmount,
		params.ToBalanceAfter,
		fmt.Sprintf("Transfer from %s", params.FromAccount.AccountNumber),
	)
	if err != nil {
		return fmt.Errorf(constants.ErrFailedToCreateCredit, err)
	}
	if err := s.ledgerRepo.Create(ctx, tx, creditEntry); err != nil {
		return fmt.Errorf(constants.ErrFailedToSaveCredit, err)
	}

	return nil
}

func (s *LedgerService) CreateExternalTransferEntries(
	ctx context.Context,
	tx repository.Tx,
	params ExternalTransferEntryParams,
) error {
	debitEntry, err := domain.NewLedgerEntry(
		params.TransactionID,
		params.FromAccount.ID,
		domain.EntryTypeDebit,
		params.DebitAmount,
		params.FromBalanceAfter,
		fmt.Sprintf("External transfer to %s (%s)", params.ToAccount.ExternalAccountName, params.ToAccount.ExternalBankCode),
	)
	if err != nil {
		return fmt.Errorf(constants.ErrFailedToCreateDebit, err)
	}
	if err := s.ledgerRepo.Create(ctx, tx, debitEntry); err != nil {
		return fmt.Errorf(constants.ErrFailedToSaveDebit, err)
	}

	creditEntry, err := domain.NewLedgerEntry(
		params.TransactionID,
		params.ToAccount.ID,
		domain.EntryTypeCredit,
		params.CreditAmount,
		domain.Zero(params.ToAccount.Currency),
		fmt.Sprintf("External transfer from %s", params.FromAccount.AccountNumber),
	)
	if err != nil {
		return fmt.Errorf(constants.ErrFailedToCreateCredit, err)
	}
	if err := s.ledgerRepo.Create(ctx, tx, creditEntry); err != nil {
		return fmt.Errorf(constants.ErrFailedToSaveCredit, err)
	}

	return nil
}

func (s *LedgerService) GetEntriesForTransaction(ctx context.Context, transactionID uuid.UUID) ([]*domain.LedgerEntry, error) {
	return s.ledgerRepo.GetByTransactionID(ctx, transactionID)
}
