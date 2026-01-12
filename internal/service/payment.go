package service

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/google/uuid"
	"github.com/rs/zerolog/log"
	"github.com/shopspring/decimal"

	"github.com/user/multi-currency-processor/internal/constants"
	"github.com/user/multi-currency-processor/internal/domain"
	"github.com/user/multi-currency-processor/internal/repository"
)

type PaymentService struct {
	db                 *sql.DB
	accountRepo        repository.AccountRepository
	transactionRepo    repository.TransactionRepository
	exchangeRateRepo   repository.ExchangeRateRepository
	idempotencyService *IdempotencyService
	accountLockService *AccountLockService
	ledgerService      *LedgerService
}

func NewPaymentService(
	db *sql.DB,
	accountRepo repository.AccountRepository,
	transactionRepo repository.TransactionRepository,
	ledgerRepo repository.LedgerRepository,
	exchangeRateRepo repository.ExchangeRateRepository,
	idempotencyService *IdempotencyService,
) *PaymentService {
	return &PaymentService{
		db:                 db,
		accountRepo:        accountRepo,
		transactionRepo:    transactionRepo,
		exchangeRateRepo:   exchangeRateRepo,
		idempotencyService: idempotencyService,
		accountLockService: NewAccountLockService(accountRepo),
		ledgerService:      NewLedgerService(ledgerRepo),
	}
}

func (s *PaymentService) ProcessInternalPayment(ctx context.Context, req InternalPaymentRequest) (*PaymentResult, error) {
	logger := log.With().
		Str("idempotency_key", req.IdempotencyKey).
		Str("from_account", req.FromAccountID.String()).
		Str("to_account", req.ToAccountID.String()).
		Logger()

	logger.Info().Msg("Processing internal payment")

	idempResult, err := s.idempotencyService.CheckIdempotency(ctx, req.IdempotencyKey, req)
	if err != nil {
		return nil, err
	}
	if idempResult.IsDuplicate {
		txn, err := s.transactionRepo.GetByID(ctx, idempResult.TransactionID)
		if err != nil {
			return nil, fmt.Errorf(constants.ErrFailedToGetTransaction, err)
		}
		logger.Info().Msg("Returning existing transaction (idempotent)")
		return &PaymentResult{Transaction: txn, IsIdempotent: true}, nil
	}

	parsedReq, err := s.validateInternalRequest(req)
	if err != nil {
		return nil, err
	}

	result, err := s.executeInternalTransfer(ctx, parsedReq, idempResult.RequestHash)
	if err != nil {
		return nil, err
	}

	logger.Info().
		Str("transaction_id", result.Transaction.ID.String()).
		Str("amount", parsedReq.amount.String()).
		Msg("Internal payment completed successfully")

	return result, nil
}

func (s *PaymentService) validateInternalRequest(req InternalPaymentRequest) (*parsedInternalRequest, error) {
	currency, err := domain.ParseCurrency(req.Currency)
	if err != nil {
		return nil, err
	}

	amount, err := domain.NewMoneyFromString(req.Amount, currency)
	if err != nil {
		return nil, fmt.Errorf(constants.ErrInvalidAmount, err)
	}

	if amount.IsZero() || amount.IsNegative() {
		return nil, fmt.Errorf(constants.ErrPositiveAmount)
	}

	if req.FromAccountID == req.ToAccountID {
		return nil, fmt.Errorf(constants.ErrSameAccount)
	}

	return &parsedInternalRequest{
		original: req,
		currency: currency,
		amount:   amount,
	}, nil
}

func (s *PaymentService) executeInternalTransfer(
	ctx context.Context,
	req *parsedInternalRequest,
	requestHash string,
) (*PaymentResult, error) {
	tx, err := s.db.BeginTx(ctx, &sql.TxOptions{Isolation: sql.LevelSerializable})
	if err != nil {
		return nil, fmt.Errorf(constants.ErrFailedToStartInternalTx, err)
	}
	defer tx.Rollback()

	accounts, err := s.accountLockService.LockAccountsForTransfer(
		ctx, tx, req.original.FromAccountID, req.original.ToAccountID,
	)
	if err != nil {
		return nil, err
	}

	if err := s.validateAccountsForTransfer(accounts.From, accounts.To, req.currency); err != nil {
		return nil, err
	}

	exchangeRate, convertedAmount, err := s.calculateConversion(ctx, accounts.From, accounts.To, req.amount)
	if err != nil {
		return nil, err
	}

	txn, err := s.createAndSaveTransaction(ctx, tx, req, accounts, exchangeRate, convertedAmount)
	if err != nil {
		return nil, err
	}

	updatedFrom, updatedTo, err := s.updateBalances(ctx, tx, accounts, req.amount, convertedAmount)
	if err != nil {
		return nil, err
	}

	err = s.ledgerService.CreateTransferEntries(ctx, tx, TransferEntryParams{
		TransactionID:    txn.ID,
		FromAccount:      accounts.From,
		ToAccount:        accounts.To,
		DebitAmount:      req.amount,
		CreditAmount:     convertedAmount,
		FromBalanceAfter: updatedFrom.Balance,
		ToBalanceAfter:   updatedTo.Balance,
	})
	if err != nil {
		return nil, err
	}

	completedTxn, err := s.completeTransaction(ctx, tx, txn)
	if err != nil {
		return nil, err
	}

	err = s.idempotencyService.StoreIdempotencyRecord(ctx, tx, req.original.IdempotencyKey, completedTxn, requestHash)
	if err != nil {
		return nil, fmt.Errorf(constants.ErrFailedToStoreIdempotency, err)
	}

	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf(constants.ErrFailedToCommitTx, err)
	}

	return &PaymentResult{Transaction: completedTxn, IsIdempotent: false}, nil
}

func (s *PaymentService) validateAccountsForTransfer(from, to *domain.Account, currency domain.Currency) error {
	if from.Status != domain.AccountStatusActive {
		return fmt.Errorf(constants.ErrSourceAccountNotActive)
	}
	if to.Status != domain.AccountStatusActive {
		return fmt.Errorf(constants.ErrDestAccountNotActive)
	}
	return nil
}

func (s *PaymentService) calculateConversion(
	ctx context.Context,
	from, to *domain.Account,
	amount domain.Money,
) (decimal.Decimal, domain.Money, error) {
	if from.Currency == to.Currency {
		if from.Currency != amount.Currency() {
			return decimal.Zero, domain.Money{}, fmt.Errorf(
				"amount currency %s does not match source account currency %s",
				amount.Currency(), from.Currency,
			)
		}
		return decimal.NewFromInt(1), amount, nil
	}

	if from.Currency != amount.Currency() {
		return decimal.Zero, domain.Money{}, fmt.Errorf(constants.ErrCurrencyMismatchPayment)
	}

	rate, err := s.exchangeRateRepo.GetRate(ctx, from.Currency, to.Currency)
	if err != nil {
		return decimal.Zero, domain.Money{}, fmt.Errorf(constants.ErrFailedToGetExchangeRate, err)
	}
	if rate == nil {
		return decimal.Zero, domain.Money{}, fmt.Errorf(constants.ErrNoExchangeRate, from.Currency, to.Currency)
	}

	convertedAmount, err := amount.Convert(to.Currency, rate.Rate)
	if err != nil {
		return decimal.Zero, domain.Money{}, fmt.Errorf(constants.ErrFailedToConvert, err)
	}

	return rate.Rate, convertedAmount, nil
}

func (s *PaymentService) createAndSaveTransaction(
	ctx context.Context,
	tx *sql.Tx,
	req *parsedInternalRequest,
	accounts *LockedAccountPair,
	exchangeRate decimal.Decimal,
	convertedAmount domain.Money,
) (*domain.Transaction, error) {
	txn, err := domain.NewTransaction(domain.NewTransactionParams{
		IdempotencyKey:  req.original.IdempotencyKey,
		TransactionType: domain.TransactionTypeInternalTransfer,
		FromAccountID:   &req.original.FromAccountID,
		ToAccountID:     &req.original.ToAccountID,
		Amount:          req.amount,
		ExchangeRate:    exchangeRate,
		ConvertedAmount: convertedAmount,
		Reference:       req.original.Reference,
		Description:     req.original.Description,
	})
	if err != nil {
		return nil, fmt.Errorf(constants.ErrFailedToCreateTransaction, err)
	}

	if err := s.transactionRepo.Create(ctx, tx, txn); err != nil {
		return nil, fmt.Errorf(constants.ErrFailedToSaveTransaction, err)
	}

	return txn, nil
}

func (s *PaymentService) updateBalances(
	ctx context.Context,
	tx *sql.Tx,
	accounts *LockedAccountPair,
	debitAmount, creditAmount domain.Money,
) (*domain.Account, *domain.Account, error) {
	if err := accounts.From.CanDebit(debitAmount); err != nil {
		return nil, nil, err
	}

	updatedFrom, err := accounts.From.Debit(debitAmount)
	if err != nil {
		return nil, nil, fmt.Errorf(constants.ErrFailedToDebit, err)
	}

	updatedTo, err := accounts.To.Credit(creditAmount)
	if err != nil {
		return nil, nil, fmt.Errorf(constants.ErrFailedToCredit, err)
	}

	if err := s.accountRepo.UpdateWithTx(ctx, tx, updatedFrom); err != nil {
		return nil, nil, fmt.Errorf(constants.ErrFailedToUpdateSource, err)
	}
	if err := s.accountRepo.UpdateWithTx(ctx, tx, updatedTo); err != nil {
		return nil, nil, fmt.Errorf(constants.ErrFailedToUpdateDest, err)
	}

	return updatedFrom, updatedTo, nil
}

func (s *PaymentService) completeTransaction(ctx context.Context, tx *sql.Tx, txn *domain.Transaction) (*domain.Transaction, error) {
	completedTxn, err := txn.Complete()
	if err != nil {
		return nil, fmt.Errorf(constants.ErrFailedToCompleteTx, err)
	}
	if err := s.transactionRepo.Update(ctx, tx, completedTxn); err != nil {
		return nil, fmt.Errorf(constants.ErrFailedToUpdateTx, err)
	}
	return completedTxn, nil
}

func (s *PaymentService) ProcessExternalPayment(ctx context.Context, req ExternalPaymentRequest) (*PaymentResult, error) {
	logger := log.With().
		Str("idempotency_key", req.IdempotencyKey).
		Str("from_account", req.FromAccountID.String()).
		Str("to_account", req.ToAccountID.String()).
		Logger()

	logger.Info().Msg("Processing external payment")

	idempResult, err := s.idempotencyService.CheckIdempotency(ctx, req.IdempotencyKey, req)
	if err != nil {
		return nil, err
	}
	if idempResult.IsDuplicate {
		txn, err := s.transactionRepo.GetByID(ctx, idempResult.TransactionID)
		if err != nil {
			return nil, fmt.Errorf(constants.ErrFailedToGetTransaction, err)
		}
		logger.Info().Msg("Returning existing transaction (idempotent)")
		return &PaymentResult{Transaction: txn, IsIdempotent: true}, nil
	}

	result, err := s.executeExternalTransfer(ctx, req, idempResult.RequestHash)
	if err != nil {
		return nil, err
	}

	logger.Info().
		Str("transaction_id", result.Transaction.ID.String()).
		Msg("External payment completed successfully")

	return result, nil
}

func (s *PaymentService) executeExternalTransfer(
	ctx context.Context,
	req ExternalPaymentRequest,
	requestHash string,
) (*PaymentResult, error) {
	currency, err := domain.ParseCurrency(req.Currency)
	if err != nil {
		return nil, err
	}

	amount, err := domain.NewMoneyFromString(req.Amount, currency)
	if err != nil {
		return nil, fmt.Errorf(constants.ErrInvalidAmount, err)
	}

	if amount.IsZero() || amount.IsNegative() {
		return nil, fmt.Errorf(constants.ErrPositiveAmount)
	}

	tx, err := s.db.BeginTx(ctx, &sql.TxOptions{Isolation: sql.LevelSerializable})
	if err != nil {
		return nil, fmt.Errorf(constants.ErrFailedToStartInternalTx, err)
	}
	defer tx.Rollback()

	fromAccount, err := s.accountLockService.LockSingleAccount(ctx, tx, req.FromAccountID)
	if err != nil {
		return nil, err
	}
	if fromAccount.IsExternal {
		return nil, fmt.Errorf(constants.ErrSourceNotExternal)
	}

	toAccount, err := s.accountRepo.GetByID(ctx, req.ToAccountID)
	if err != nil {
		return nil, fmt.Errorf(constants.ErrFailedToGetExternal, err)
	}
	if toAccount == nil {
		return nil, fmt.Errorf(constants.ErrExternalAccountNotFound, req.ToAccountID)
	}

	if err := s.validateExternalTransfer(fromAccount, toAccount, currency); err != nil {
		return nil, err
	}

	exchangeRate, convertedAmount, err := s.calculateConversion(ctx, fromAccount, toAccount, amount)
	if err != nil {
		return nil, err
	}

	if err := fromAccount.CanDebit(amount); err != nil {
		return nil, err
	}

	return s.processExternalTransfer(ctx, tx, processExternalTransferParams{
		req:             req,
		fromAccount:     fromAccount,
		toAccount:       toAccount,
		amount:          amount,
		exchangeRate:    exchangeRate,
		convertedAmount: convertedAmount,
		requestHash:     requestHash,
	})
}

type processExternalTransferParams struct {
	req             ExternalPaymentRequest
	fromAccount     *domain.Account
	toAccount       *domain.Account
	amount          domain.Money
	exchangeRate    decimal.Decimal
	convertedAmount domain.Money
	requestHash     string
}

func (s *PaymentService) processExternalTransfer(
	ctx context.Context,
	tx *sql.Tx,
	params processExternalTransferParams,
) (*PaymentResult, error) {
	txn, err := domain.NewTransaction(domain.NewTransactionParams{
		IdempotencyKey:  params.req.IdempotencyKey,
		TransactionType: domain.TransactionTypeExternalTransfer,
		FromAccountID:   &params.req.FromAccountID,
		ToAccountID:     &params.req.ToAccountID,
		Amount:          params.amount,
		ExchangeRate:    params.exchangeRate,
		ConvertedAmount: params.convertedAmount,
		Reference:       params.req.Reference,
		Description:     params.req.Description,
	})
	if err != nil {
		return nil, fmt.Errorf(constants.ErrFailedToCreateTransaction, err)
	}
	txn.AddMetadata("external_bank_code", params.toAccount.ExternalBankCode)
	txn.AddMetadata("external_account_number", params.toAccount.ExternalAccountNumber)
	txn.AddMetadata("external_account_name", params.toAccount.ExternalAccountName)

	if err := s.transactionRepo.Create(ctx, tx, txn); err != nil {
		return nil, fmt.Errorf(constants.ErrFailedToSaveTransaction, err)
	}

	updatedFrom, err := params.fromAccount.Debit(params.amount)
	if err != nil {
		return nil, fmt.Errorf(constants.ErrFailedToDebit, err)
	}
	if err := s.accountRepo.UpdateWithTx(ctx, tx, updatedFrom); err != nil {
		return nil, fmt.Errorf(constants.ErrFailedToUpdateSource, err)
	}

	err = s.ledgerService.CreateExternalTransferEntries(ctx, tx, ExternalTransferEntryParams{
		TransactionID:    txn.ID,
		FromAccount:      params.fromAccount,
		ToAccount:        params.toAccount,
		DebitAmount:      params.amount,
		CreditAmount:     params.convertedAmount,
		FromBalanceAfter: updatedFrom.Balance,
	})
	if err != nil {
		return nil, err
	}

	completedTxn, err := s.completeTransaction(ctx, tx, txn)
	if err != nil {
		return nil, err
	}

	err = s.idempotencyService.StoreIdempotencyRecord(ctx, tx, params.req.IdempotencyKey, completedTxn, params.requestHash)
	if err != nil {
		return nil, fmt.Errorf(constants.ErrFailedToStoreIdempotency, err)
	}

	if err := tx.Commit(); err != nil {
		return nil, fmt.Errorf(constants.ErrFailedToCommitTx, err)
	}

	return &PaymentResult{Transaction: completedTxn, IsIdempotent: false}, nil
}

func (s *PaymentService) validateExternalTransfer(from, to *domain.Account, currency domain.Currency) error {
	if !to.IsExternal {
		return fmt.Errorf(constants.ErrDestMustBeExternal)
	}
	if from.Status != domain.AccountStatusActive {
		return fmt.Errorf(constants.ErrSourceAccountNotActive)
	}
	if from.Currency != currency {
		return fmt.Errorf(constants.ErrCurrencyMismatchPayment)
	}
	return nil
}

func (s *PaymentService) GetTransaction(ctx context.Context, id uuid.UUID) (*domain.Transaction, error) {
	return s.transactionRepo.GetByID(ctx, id)
}

func (s *PaymentService) GetTransactionsByAccount(ctx context.Context, accountID uuid.UUID, limit, offset int) ([]*domain.Transaction, error) {
	return s.transactionRepo.GetByAccountID(ctx, accountID, limit, offset)
}

func (s *PaymentService) GetLedgerEntries(ctx context.Context, transactionID uuid.UUID) ([]*domain.LedgerEntry, error) {
	return s.ledgerService.GetEntriesForTransaction(ctx, transactionID)
}
