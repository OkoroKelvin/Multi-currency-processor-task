package postgres

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"

	"github.com/user/multi-currency-processor/internal/constants"
	"github.com/user/multi-currency-processor/internal/domain"
	"github.com/user/multi-currency-processor/internal/repository"
)

type AccountRepository struct {
	db *sql.DB
}

func NewAccountRepository(db *sql.DB) *AccountRepository {
	return &AccountRepository{db: db}
}

var _ repository.AccountRepository = (*AccountRepository)(nil)

func (r *AccountRepository) Create(ctx context.Context, account *domain.Account) error {
	query := `
		INSERT INTO accounts (
			id, user_id, account_number, currency, balance, account_type,
			is_external, external_bank_code, external_account_number, external_account_name,
			status, version, created_at, updated_at
		) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14)
	`

	_, err := r.db.ExecContext(ctx, query,
		account.ID,
		account.UserID,
		account.AccountNumber,
		account.Currency,
		account.Balance.Amount(),
		account.AccountType,
		account.IsExternal,
		nullString(account.ExternalBankCode),
		nullString(account.ExternalAccountNumber),
		nullString(account.ExternalAccountName),
		account.Status,
		account.Version,
		account.CreatedAt,
		account.UpdatedAt,
	)

	if err != nil {
		return fmt.Errorf("failed to create account: %w", err)
	}

	return nil
}

func (r *AccountRepository) GetByID(ctx context.Context, id uuid.UUID) (*domain.Account, error) {
	query := `
		SELECT id, user_id, account_number, currency, balance, account_type,
			   is_external, external_bank_code, external_account_number, external_account_name,
			   status, version, created_at, updated_at
		FROM accounts
		WHERE id = $1
	`

	return r.scanAccount(r.db.QueryRowContext(ctx, query, id))
}

func (r *AccountRepository) GetByIDForUpdate(ctx context.Context, tx *sql.Tx, id uuid.UUID) (*domain.Account, error) {
	query := `
		SELECT id, user_id, account_number, currency, balance, account_type,
			   is_external, external_bank_code, external_account_number, external_account_name,
			   status, version, created_at, updated_at
		FROM accounts
		WHERE id = $1
		FOR UPDATE
	`

	return r.scanAccount(tx.QueryRowContext(ctx, query, id))
}

func (r *AccountRepository) GetByUserID(ctx context.Context, userID uuid.UUID) ([]*domain.Account, error) {
	query := `
		SELECT id, user_id, account_number, currency, balance, account_type,
			   is_external, external_bank_code, external_account_number, external_account_name,
			   status, version, created_at, updated_at
		FROM accounts
		WHERE user_id = $1
		ORDER BY created_at
	`

	rows, err := r.db.QueryContext(ctx, query, userID)
	if err != nil {
		return nil, fmt.Errorf("failed to get accounts by user ID: %w", err)
	}
	defer rows.Close()

	return r.scanAccounts(rows)
}

func (r *AccountRepository) GetByAccountNumber(ctx context.Context, accountNumber string) (*domain.Account, error) {
	query := `
		SELECT id, user_id, account_number, currency, balance, account_type,
			   is_external, external_bank_code, external_account_number, external_account_name,
			   status, version, created_at, updated_at
		FROM accounts
		WHERE account_number = $1
	`

	return r.scanAccount(r.db.QueryRowContext(ctx, query, accountNumber))
}

func (r *AccountRepository) Update(ctx context.Context, account *domain.Account) error {
	query := `
		UPDATE accounts
		SET balance = $1, status = $2, version = $3, updated_at = $4
		WHERE id = $5 AND version = $6
	`

	result, err := r.db.ExecContext(ctx, query,
		account.Balance.Amount(),
		account.Status,
		account.Version,
		account.UpdatedAt,
		account.ID,
		account.Version-1,
	)

	if err != nil {
		return fmt.Errorf("failed to update account: %w", err)
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf(constants.ErrFailedToGetAffectedRows, err)
	}

	if rows == 0 {
		return fmt.Errorf(constants.ErrOptimisticLock)
	}

	return nil
}

func (r *AccountRepository) UpdateWithTx(ctx context.Context, tx *sql.Tx, account *domain.Account) error {
	query := `
		UPDATE accounts
		SET balance = $1, status = $2, version = version + 1, updated_at = NOW()
		WHERE id = $3
	`

	result, err := tx.ExecContext(ctx, query,
		account.Balance.Amount(),
		account.Status,
		account.ID,
	)

	if err != nil {
		return fmt.Errorf("failed to update account: %w", err)
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf(constants.ErrFailedToGetAffectedRows, err)
	}

	if rows == 0 {
		return fmt.Errorf("account not found: %s", account.ID)
	}

	return nil
}

func (r *AccountRepository) List(ctx context.Context, limit, offset int) ([]*domain.Account, error) {
	query := `
		SELECT id, user_id, account_number, currency, balance, account_type,
			   is_external, external_bank_code, external_account_number, external_account_name,
			   status, version, created_at, updated_at
		FROM accounts
		ORDER BY created_at DESC
		LIMIT $1 OFFSET $2
	`

	rows, err := r.db.QueryContext(ctx, query, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("failed to list accounts: %w", err)
	}
	defer rows.Close()

	return r.scanAccounts(rows)
}

func (r *AccountRepository) scanAccount(row *sql.Row) (*domain.Account, error) {
	var (
		account        domain.Account
		userID         sql.NullString
		balanceDecimal decimal.Decimal
		currencyStr    string
		extBankCode    sql.NullString
		extAccountNum  sql.NullString
		extAccountName sql.NullString
		accountTypeStr string
		statusStr      string
	)

	err := row.Scan(
		&account.ID,
		&userID,
		&account.AccountNumber,
		&currencyStr,
		&balanceDecimal,
		&accountTypeStr,
		&account.IsExternal,
		&extBankCode,
		&extAccountNum,
		&extAccountName,
		&statusStr,
		&account.Version,
		&account.CreatedAt,
		&account.UpdatedAt,
	)

	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("failed to scan account: %w", err)
	}

	currency, err := domain.ParseCurrency(currencyStr)
	if err != nil {
		return nil, fmt.Errorf("failed to parse currency: %w", err)
	}
	account.Currency = currency

	balance, err := domain.NewMoney(balanceDecimal, currency)
	if err != nil {
		return nil, fmt.Errorf("failed to create balance: %w", err)
	}
	account.Balance = balance

	if userID.Valid {
		uid, err := uuid.Parse(userID.String)
		if err != nil {
			return nil, fmt.Errorf("failed to parse user ID: %w", err)
		}
		account.UserID = &uid
	}

	if extBankCode.Valid {
		account.ExternalBankCode = extBankCode.String
	}
	if extAccountNum.Valid {
		account.ExternalAccountNumber = extAccountNum.String
	}
	if extAccountName.Valid {
		account.ExternalAccountName = extAccountName.String
	}

	account.AccountType = domain.AccountType(accountTypeStr)
	account.Status = domain.AccountStatus(statusStr)

	return &account, nil
}

func (r *AccountRepository) scanAccounts(rows *sql.Rows) ([]*domain.Account, error) {
	var accounts []*domain.Account

	for rows.Next() {
		account, err := r.scanAccountRow(rows)
		if err != nil {
			return nil, err
		}
		accounts = append(accounts, account)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating accounts: %w", err)
	}

	return accounts, nil
}

type accountScanRow struct {
	account        domain.Account
	userID         sql.NullString
	balanceDecimal decimal.Decimal
	currencyStr    string
	extBankCode    sql.NullString
	extAccountNum  sql.NullString
	extAccountName sql.NullString
	accountTypeStr string
	statusStr      string
}

func (r *AccountRepository) scanAccountRow(rows *sql.Rows) (*domain.Account, error) {
	var row accountScanRow

	err := rows.Scan(
		&row.account.ID,
		&row.userID,
		&row.account.AccountNumber,
		&row.currencyStr,
		&row.balanceDecimal,
		&row.accountTypeStr,
		&row.account.IsExternal,
		&row.extBankCode,
		&row.extAccountNum,
		&row.extAccountName,
		&row.statusStr,
		&row.account.Version,
		&row.account.CreatedAt,
		&row.account.UpdatedAt,
	)

	if err != nil {
		return nil, fmt.Errorf("failed to scan account: %w", err)
	}

	return row.toAccount()
}

func (row *accountScanRow) toAccount() (*domain.Account, error) {
	currency, err := domain.ParseCurrency(row.currencyStr)
	if err != nil {
		return nil, fmt.Errorf("failed to parse currency: %w", err)
	}
	row.account.Currency = currency

	balance, err := domain.NewMoney(row.balanceDecimal, currency)
	if err != nil {
		return nil, fmt.Errorf("failed to create balance: %w", err)
	}
	row.account.Balance = balance

	if err := row.parseUserID(); err != nil {
		return nil, err
	}

	row.parseNullableFields()

	row.account.AccountType = domain.AccountType(row.accountTypeStr)
	row.account.Status = domain.AccountStatus(row.statusStr)

	return &row.account, nil
}

func (row *accountScanRow) parseUserID() error {
	if row.userID.Valid {
		uid, err := uuid.Parse(row.userID.String)
		if err != nil {
			return fmt.Errorf("failed to parse user ID: %w", err)
		}
		row.account.UserID = &uid
	}
	return nil
}

func (row *accountScanRow) parseNullableFields() {
	if row.extBankCode.Valid {
		row.account.ExternalBankCode = row.extBankCode.String
	}
	if row.extAccountNum.Valid {
		row.account.ExternalAccountNumber = row.extAccountNum.String
	}
	if row.extAccountName.Valid {
		row.account.ExternalAccountName = row.extAccountName.String
	}
}

func nullString(s string) sql.NullString {
	if s == "" {
		return sql.NullString{Valid: false}
	}
	return sql.NullString{String: s, Valid: true}
}
