package postgres

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"

	"github.com/user/multi-currency-processor/internal/constants"
	"github.com/user/multi-currency-processor/internal/domain"
	"github.com/user/multi-currency-processor/internal/repository"
)

type TransactionRepository struct {
	db *sql.DB
}

func NewTransactionRepository(db *sql.DB) *TransactionRepository {
	return &TransactionRepository{db: db}
}

var _ repository.TransactionRepository = (*TransactionRepository)(nil)

func (r *TransactionRepository) Create(ctx context.Context, tx *sql.Tx, transaction *domain.Transaction) error {
	metadataJSON, err := transaction.MetadataJSON()
	if err != nil {
		return fmt.Errorf("failed to marshal metadata: %w", err)
	}

	query := `
		INSERT INTO transactions (
			id, idempotency_key, transaction_type, status,
			from_account_id, to_account_id,
			amount, currency, exchange_rate, converted_amount, converted_currency,
			reference, description, metadata, failure_reason,
			created_at, completed_at
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16, $17)
	`

	_, err = tx.ExecContext(ctx, query,
		transaction.ID,
		transaction.IdempotencyKey,
		transaction.TransactionType,
		transaction.Status,
		transaction.FromAccountID,
		transaction.ToAccountID,
		transaction.Amount.Amount(),
		transaction.Currency,
		transaction.ExchangeRate,
		transaction.ConvertedAmount.Amount(),
		transaction.ConvertedCurrency,
		nullString(transaction.Reference),
		nullString(transaction.Description),
		metadataJSON,
		nullString(transaction.FailureReason),
		transaction.CreatedAt,
		transaction.CompletedAt,
	)

	if err != nil {
		return fmt.Errorf("failed to create transaction: %w", err)
	}

	return nil
}

func (r *TransactionRepository) GetByID(ctx context.Context, id uuid.UUID) (*domain.Transaction, error) {
	query := `
		SELECT id, idempotency_key, transaction_type, status,
			   from_account_id, to_account_id,
			   amount, currency, exchange_rate, converted_amount, converted_currency,
			   reference, description, metadata, failure_reason,
			   created_at, completed_at
		FROM transactions
		WHERE id = $1
	`

	return r.scanTransaction(r.db.QueryRowContext(ctx, query, id))
}

func (r *TransactionRepository) GetByIdempotencyKey(ctx context.Context, key string) (*domain.Transaction, error) {
	query := `
		SELECT id, idempotency_key, transaction_type, status,
			   from_account_id, to_account_id,
			   amount, currency, exchange_rate, converted_amount, converted_currency,
			   reference, description, metadata, failure_reason,
			   created_at, completed_at
		FROM transactions
		WHERE idempotency_key = $1
	`

	return r.scanTransaction(r.db.QueryRowContext(ctx, query, key))
}

func (r *TransactionRepository) Update(ctx context.Context, tx *sql.Tx, transaction *domain.Transaction) error {
	query := `
		UPDATE transactions
		SET status = $1, failure_reason = $2, completed_at = $3
		WHERE id = $4
	`

	_, err := tx.ExecContext(ctx, query,
		transaction.Status,
		nullString(transaction.FailureReason),
		transaction.CompletedAt,
		transaction.ID,
	)

	if err != nil {
		return fmt.Errorf("failed to update transaction: %w", err)
	}

	return nil
}

func (r *TransactionRepository) GetByAccountID(ctx context.Context, accountID uuid.UUID, limit, offset int) ([]*domain.Transaction, error) {
	query := `
		SELECT id, idempotency_key, transaction_type, status,
			   from_account_id, to_account_id,
			   amount, currency, exchange_rate, converted_amount, converted_currency,
			   reference, description, metadata, failure_reason,
			   created_at, completed_at
		FROM transactions
		WHERE from_account_id = $1 OR to_account_id = $1
		ORDER BY created_at DESC
		LIMIT $2 OFFSET $3
	`

	rows, err := r.db.QueryContext(ctx, query, accountID, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("failed to get transactions by account ID: %w", err)
	}
	defer rows.Close()

	return r.scanTransactions(rows)
}

func (r *TransactionRepository) List(ctx context.Context, filter repository.TransactionFilter) ([]*domain.Transaction, error) {
	query := `
		SELECT id, idempotency_key, transaction_type, status,
			   from_account_id, to_account_id,
			   amount, currency, exchange_rate, converted_amount, converted_currency,
			   reference, description, metadata, failure_reason,
			   created_at, completed_at
		FROM transactions
		WHERE 1=1
	`

	args := []interface{}{}
	argIndex := 1

	if filter.AccountID != nil {
		query += fmt.Sprintf(" AND (from_account_id = $%d OR to_account_id = $%d)", argIndex, argIndex)
		args = append(args, *filter.AccountID)
		argIndex++
	}

	if filter.Status != nil {
		query += fmt.Sprintf(" AND status = $%d", argIndex)
		args = append(args, *filter.Status)
		argIndex++
	}

	if filter.TransactionType != nil {
		query += fmt.Sprintf(" AND transaction_type = $%d", argIndex)
		args = append(args, *filter.TransactionType)
		argIndex++
	}

	if filter.FromDate != nil {
		query += fmt.Sprintf(" AND created_at >= $%d", argIndex)
		args = append(args, *filter.FromDate)
		argIndex++
	}

	if filter.ToDate != nil {
		query += fmt.Sprintf(" AND created_at <= $%d", argIndex)
		args = append(args, *filter.ToDate)
		argIndex++
	}

	query += fmt.Sprintf(" ORDER BY created_at DESC LIMIT $%d OFFSET $%d", argIndex, argIndex+1)
	args = append(args, filter.Limit, filter.Offset)

	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("failed to list transactions: %w", err)
	}
	defer rows.Close()

	return r.scanTransactions(rows)
}

func (r *TransactionRepository) scanTransaction(row *sql.Row) (*domain.Transaction, error) {
	var (
		txn               domain.Transaction
		fromAccountID     sql.NullString
		toAccountID       sql.NullString
		amountDecimal     decimal.Decimal
		currencyStr       string
		convAmountDecimal decimal.Decimal
		convCurrencyStr   string
		txnTypeStr        string
		statusStr         string
		reference         sql.NullString
		description       sql.NullString
		metadataJSON      sql.NullString
		failureReason     sql.NullString
		completedAt       sql.NullTime
	)

	err := row.Scan(
		&txn.ID,
		&txn.IdempotencyKey,
		&txnTypeStr,
		&statusStr,
		&fromAccountID,
		&toAccountID,
		&amountDecimal,
		&currencyStr,
		&txn.ExchangeRate,
		&convAmountDecimal,
		&convCurrencyStr,
		&reference,
		&description,
		&metadataJSON,
		&failureReason,
		&txn.CreatedAt,
		&completedAt,
	)

	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf(constants.ErrFailedToScanTransaction, err)
	}

	currency, _ := domain.ParseCurrency(currencyStr)
	convCurrency, _ := domain.ParseCurrency(convCurrencyStr)

	txn.Currency = currency
	txn.Amount, _ = domain.NewMoney(amountDecimal, currency)
	txn.ConvertedCurrency = convCurrency
	txn.ConvertedAmount, _ = domain.NewMoney(convAmountDecimal, convCurrency)

	txn.TransactionType = domain.TransactionType(txnTypeStr)
	txn.Status = domain.TransactionStatus(statusStr)

	if fromAccountID.Valid {
		id, _ := uuid.Parse(fromAccountID.String)
		txn.FromAccountID = &id
	}
	if toAccountID.Valid {
		id, _ := uuid.Parse(toAccountID.String)
		txn.ToAccountID = &id
	}
	if reference.Valid {
		txn.Reference = reference.String
	}
	if description.Valid {
		txn.Description = description.String
	}
	if failureReason.Valid {
		txn.FailureReason = failureReason.String
	}
	if completedAt.Valid {
		txn.CompletedAt = &completedAt.Time
	}

	if metadataJSON.Valid && metadataJSON.String != "" {
		if err := json.Unmarshal([]byte(metadataJSON.String), &txn.Metadata); err != nil {
			txn.Metadata = make(map[string]interface{})
		}
	} else {
		txn.Metadata = make(map[string]interface{})
	}

	return &txn, nil
}

func (r *TransactionRepository) scanTransactions(rows *sql.Rows) ([]*domain.Transaction, error) {
	var transactions []*domain.Transaction

	for rows.Next() {
		txn, err := r.scanTransactionRow(rows)
		if err != nil {
			return nil, err
		}
		transactions = append(transactions, txn)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating transactions: %w", err)
	}

	return transactions, nil
}

type transactionScanRow struct {
	txn               domain.Transaction
	fromAccountID     sql.NullString
	toAccountID       sql.NullString
	amountDecimal     decimal.Decimal
	currencyStr       string
	convAmountDecimal decimal.Decimal
	convCurrencyStr   string
	txnTypeStr        string
	statusStr         string
	reference         sql.NullString
	description       sql.NullString
	metadataJSON      sql.NullString
	failureReason     sql.NullString
	completedAt       sql.NullTime
}

func (r *TransactionRepository) scanTransactionRow(rows *sql.Rows) (*domain.Transaction, error) {
	var row transactionScanRow

	err := rows.Scan(
		&row.txn.ID,
		&row.txn.IdempotencyKey,
		&row.txnTypeStr,
		&row.statusStr,
		&row.fromAccountID,
		&row.toAccountID,
		&row.amountDecimal,
		&row.currencyStr,
		&row.txn.ExchangeRate,
		&row.convAmountDecimal,
		&row.convCurrencyStr,
		&row.reference,
		&row.description,
		&row.metadataJSON,
		&row.failureReason,
		&row.txn.CreatedAt,
		&row.completedAt,
	)

	if err != nil {
		return nil, fmt.Errorf(constants.ErrFailedToScanTransaction, err)
	}

	return row.toTransaction(), nil
}

func (row *transactionScanRow) toTransaction() *domain.Transaction {
	currency, _ := domain.ParseCurrency(row.currencyStr)
	convCurrency, _ := domain.ParseCurrency(row.convCurrencyStr)

	row.txn.Currency = currency
	row.txn.Amount, _ = domain.NewMoney(row.amountDecimal, currency)
	row.txn.ConvertedCurrency = convCurrency
	row.txn.ConvertedAmount, _ = domain.NewMoney(row.convAmountDecimal, convCurrency)

	row.txn.TransactionType = domain.TransactionType(row.txnTypeStr)
	row.txn.Status = domain.TransactionStatus(row.statusStr)

	row.parseNullableFields()
	row.parseMetadata()

	return &row.txn
}

func (row *transactionScanRow) parseNullableFields() {
	if row.fromAccountID.Valid {
		id, _ := uuid.Parse(row.fromAccountID.String)
		row.txn.FromAccountID = &id
	}
	if row.toAccountID.Valid {
		id, _ := uuid.Parse(row.toAccountID.String)
		row.txn.ToAccountID = &id
	}
	if row.reference.Valid {
		row.txn.Reference = row.reference.String
	}
	if row.description.Valid {
		row.txn.Description = row.description.String
	}
	if row.failureReason.Valid {
		row.txn.FailureReason = row.failureReason.String
	}
	if row.completedAt.Valid {
		row.txn.CompletedAt = &row.completedAt.Time
	}
}

func (row *transactionScanRow) parseMetadata() {
	row.txn.Metadata = make(map[string]interface{})
	if row.metadataJSON.Valid && row.metadataJSON.String != "" {
		_ = json.Unmarshal([]byte(row.metadataJSON.String), &row.txn.Metadata)
	}
}

type LedgerRepository struct {
	db *sql.DB
}

func NewLedgerRepository(db *sql.DB) *LedgerRepository {
	return &LedgerRepository{db: db}
}

var _ repository.LedgerRepository = (*LedgerRepository)(nil)

func (r *LedgerRepository) Create(ctx context.Context, tx *sql.Tx, entry *domain.LedgerEntry) error {
	query := `
		INSERT INTO ledger_entries (
			id, transaction_id, account_id, entry_type,
			amount, currency, balance_after, description, created_at
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
	`

	_, err := tx.ExecContext(ctx, query,
		entry.ID,
		entry.TransactionID,
		entry.AccountID,
		entry.EntryType,
		entry.Amount.Amount(),
		entry.Amount.Currency(),
		entry.BalanceAfter.Amount(),
		entry.Description,
		entry.CreatedAt,
	)

	if err != nil {
		return fmt.Errorf("failed to create ledger entry: %w", err)
	}

	return nil
}

func (r *LedgerRepository) GetByTransactionID(ctx context.Context, transactionID uuid.UUID) ([]*domain.LedgerEntry, error) {
	query := `
		SELECT id, transaction_id, account_id, entry_type,
			   amount, currency, balance_after, description, created_at
		FROM ledger_entries
		WHERE transaction_id = $1
		ORDER BY created_at
	`

	rows, err := r.db.QueryContext(ctx, query, transactionID)
	if err != nil {
		return nil, fmt.Errorf(constants.ErrFailedToGetLedgerEntries, err)
	}
	defer rows.Close()

	return r.scanLedgerEntries(rows)
}

func (r *LedgerRepository) GetByAccountID(ctx context.Context, accountID uuid.UUID, limit, offset int) ([]*domain.LedgerEntry, error) {
	query := `
		SELECT id, transaction_id, account_id, entry_type,
			   amount, currency, balance_after, description, created_at
		FROM ledger_entries
		WHERE account_id = $1
		ORDER BY created_at DESC
		LIMIT $2 OFFSET $3
	`

	rows, err := r.db.QueryContext(ctx, query, accountID, limit, offset)
	if err != nil {
		return nil, fmt.Errorf(constants.ErrFailedToGetLedgerEntries, err)
	}
	defer rows.Close()

	return r.scanLedgerEntries(rows)
}

func (r *LedgerRepository) scanLedgerEntries(rows *sql.Rows) ([]*domain.LedgerEntry, error) {
	var entries []*domain.LedgerEntry

	for rows.Next() {
		var (
			entry          domain.LedgerEntry
			amountDecimal  decimal.Decimal
			currencyStr    string
			balanceDecimal decimal.Decimal
			entryTypeStr   string
			description    sql.NullString
		)

		err := rows.Scan(
			&entry.ID,
			&entry.TransactionID,
			&entry.AccountID,
			&entryTypeStr,
			&amountDecimal,
			&currencyStr,
			&balanceDecimal,
			&description,
			&entry.CreatedAt,
		)

		if err != nil {
			return nil, fmt.Errorf("failed to scan ledger entry: %w", err)
		}

		currency, _ := domain.ParseCurrency(currencyStr)
		entry.Amount, _ = domain.NewMoney(amountDecimal, currency)
		entry.BalanceAfter, _ = domain.NewMoney(balanceDecimal, currency)
		entry.EntryType = domain.EntryType(entryTypeStr)

		if description.Valid {
			entry.Description = description.String
		}

		entries = append(entries, &entry)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating ledger entries: %w", err)
	}

	return entries, nil
}

type IdempotencyRepository struct {
	db *sql.DB
}

func NewIdempotencyRepository(db *sql.DB) *IdempotencyRepository {
	return &IdempotencyRepository{db: db}
}

var _ repository.IdempotencyRepository = (*IdempotencyRepository)(nil)

func (r *IdempotencyRepository) Get(ctx context.Context, key string) (*repository.IdempotencyRecord, error) {
	query := `
		SELECT key, transaction_id, request_hash, response_status, response_body, created_at, expires_at
		FROM idempotency_keys
		WHERE key = $1 AND expires_at > NOW()
	`

	var record repository.IdempotencyRecord
	err := r.db.QueryRowContext(ctx, query, key).Scan(
		&record.Key,
		&record.TransactionID,
		&record.RequestHash,
		&record.ResponseStatus,
		&record.ResponseBody,
		&record.CreatedAt,
		&record.ExpiresAt,
	)

	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get idempotency record: %w", err)
	}

	return &record, nil
}

func (r *IdempotencyRepository) Create(ctx context.Context, tx *sql.Tx, record *repository.IdempotencyRecord) error {
	query := `
		INSERT INTO idempotency_keys (key, transaction_id, request_hash, response_status, response_body, created_at, expires_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
		ON CONFLICT (key) DO NOTHING
	`

	_, err := tx.ExecContext(ctx, query,
		record.Key,
		record.TransactionID,
		record.RequestHash,
		record.ResponseStatus,
		record.ResponseBody,
		record.CreatedAt,
		record.ExpiresAt,
	)

	if err != nil {
		return fmt.Errorf("failed to create idempotency record: %w", err)
	}

	return nil
}

func (r *IdempotencyRepository) DeleteExpired(ctx context.Context) (int64, error) {
	query := `DELETE FROM idempotency_keys WHERE expires_at < NOW()`

	result, err := r.db.ExecContext(ctx, query)
	if err != nil {
		return 0, fmt.Errorf("failed to delete expired records: %w", err)
	}

	count, err := result.RowsAffected()
	if err != nil {
		return 0, fmt.Errorf(constants.ErrFailedToGetAffectedRows, err)
	}

	return count, nil
}
