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

type UserRepository struct {
	db *sql.DB
}

func NewUserRepository(db *sql.DB) *UserRepository {
	return &UserRepository{db: db}
}

var _ repository.UserRepository = (*UserRepository)(nil)

func (r *UserRepository) Create(ctx context.Context, user *domain.User) error {
	query := `
		INSERT INTO users (id, email, full_name, status, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6)
	`

	_, err := r.db.ExecContext(ctx, query,
		user.ID,
		user.Email,
		user.FullName,
		user.Status,
		user.CreatedAt,
		user.UpdatedAt,
	)

	if err != nil {
		return fmt.Errorf("failed to create user: %w", err)
	}

	return nil
}

func (r *UserRepository) GetByID(ctx context.Context, id uuid.UUID) (*domain.User, error) {
	query := `
		SELECT id, email, full_name, status, created_at, updated_at
		FROM users
		WHERE id = $1
	`

	var user domain.User
	var statusStr string

	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&user.ID,
		&user.Email,
		&user.FullName,
		&statusStr,
		&user.CreatedAt,
		&user.UpdatedAt,
	)

	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get user: %w", err)
	}

	user.Status = domain.UserStatus(statusStr)
	return &user, nil
}

func (r *UserRepository) GetByEmail(ctx context.Context, email string) (*domain.User, error) {
	query := `
		SELECT id, email, full_name, status, created_at, updated_at
		FROM users
		WHERE email = $1
	`

	var user domain.User
	var statusStr string

	err := r.db.QueryRowContext(ctx, query, email).Scan(
		&user.ID,
		&user.Email,
		&user.FullName,
		&statusStr,
		&user.CreatedAt,
		&user.UpdatedAt,
	)

	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get user: %w", err)
	}

	user.Status = domain.UserStatus(statusStr)
	return &user, nil
}

func (r *UserRepository) Update(ctx context.Context, user *domain.User) error {
	query := `
		UPDATE users
		SET email = $1, full_name = $2, status = $3, updated_at = $4
		WHERE id = $5
	`

	result, err := r.db.ExecContext(ctx, query,
		user.Email,
		user.FullName,
		user.Status,
		user.UpdatedAt,
		user.ID,
	)

	if err != nil {
		return fmt.Errorf("failed to update user: %w", err)
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf(constants.ErrFailedToGetAffectedRows, err)
	}

	if rows == 0 {
		return fmt.Errorf("user not found: %s", user.ID)
	}

	return nil
}

func (r *UserRepository) List(ctx context.Context, limit, offset int) ([]*domain.User, error) {
	query := `
		SELECT id, email, full_name, status, created_at, updated_at
		FROM users
		ORDER BY created_at DESC
		LIMIT $1 OFFSET $2
	`

	rows, err := r.db.QueryContext(ctx, query, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("failed to list users: %w", err)
	}
	defer rows.Close()

	var users []*domain.User

	for rows.Next() {
		var user domain.User
		var statusStr string

		err := rows.Scan(
			&user.ID,
			&user.Email,
			&user.FullName,
			&statusStr,
			&user.CreatedAt,
			&user.UpdatedAt,
		)

		if err != nil {
			return nil, fmt.Errorf("failed to scan user: %w", err)
		}

		user.Status = domain.UserStatus(statusStr)
		users = append(users, &user)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating users: %w", err)
	}

	return users, nil
}

type ExchangeRateRepository struct {
	db *sql.DB
}

func NewExchangeRateRepository(db *sql.DB) *ExchangeRateRepository {
	return &ExchangeRateRepository{db: db}
}

var _ repository.ExchangeRateRepository = (*ExchangeRateRepository)(nil)

func (r *ExchangeRateRepository) GetRate(ctx context.Context, from, to domain.Currency) (*domain.ExchangeRate, error) {
	query := `
		SELECT id, from_currency, to_currency, rate, effective_at, expires_at, source, created_at
		FROM exchange_rates
		WHERE from_currency = $1 AND to_currency = $2
		  AND effective_at <= NOW()
		  AND (expires_at IS NULL OR expires_at > NOW())
		ORDER BY effective_at DESC
		LIMIT 1
	`

	var rate domain.ExchangeRate
	var fromCurrency, toCurrency string
	var rateDecimal decimal.Decimal
	var expiresAt sql.NullTime

	err := r.db.QueryRowContext(ctx, query, from, to).Scan(
		&rate.ID,
		&fromCurrency,
		&toCurrency,
		&rateDecimal,
		&rate.EffectiveAt,
		&expiresAt,
		&rate.Source,
		&rate.CreatedAt,
	)

	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get exchange rate: %w", err)
	}

	rate.FromCurrency, _ = domain.ParseCurrency(fromCurrency)
	rate.ToCurrency, _ = domain.ParseCurrency(toCurrency)
	rate.Rate = rateDecimal

	if expiresAt.Valid {
		rate.ExpiresAt = &expiresAt.Time
	}

	return &rate, nil
}

func (r *ExchangeRateRepository) GetAllRates(ctx context.Context) ([]*domain.ExchangeRate, error) {
	query := `
		SELECT DISTINCT ON (from_currency, to_currency)
			   id, from_currency, to_currency, rate, effective_at, expires_at, source, created_at
		FROM exchange_rates
		WHERE effective_at <= NOW()
		  AND (expires_at IS NULL OR expires_at > NOW())
		ORDER BY from_currency, to_currency, effective_at DESC
	`

	rows, err := r.db.QueryContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("failed to get exchange rates: %w", err)
	}
	defer rows.Close()

	var rates []*domain.ExchangeRate

	for rows.Next() {
		var rate domain.ExchangeRate
		var fromCurrency, toCurrency string
		var rateDecimal decimal.Decimal
		var expiresAt sql.NullTime

		err := rows.Scan(
			&rate.ID,
			&fromCurrency,
			&toCurrency,
			&rateDecimal,
			&rate.EffectiveAt,
			&expiresAt,
			&rate.Source,
			&rate.CreatedAt,
		)

		if err != nil {
			return nil, fmt.Errorf("failed to scan exchange rate: %w", err)
		}

		rate.FromCurrency, _ = domain.ParseCurrency(fromCurrency)
		rate.ToCurrency, _ = domain.ParseCurrency(toCurrency)
		rate.Rate = rateDecimal

		if expiresAt.Valid {
			rate.ExpiresAt = &expiresAt.Time
		}

		rates = append(rates, &rate)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating exchange rates: %w", err)
	}

	return rates, nil
}
func (r *ExchangeRateRepository) Create(ctx context.Context, rate *domain.ExchangeRate) error {
	query := `
		INSERT INTO exchange_rates (id, from_currency, to_currency, rate, effective_at, expires_at, source, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
	`

	_, err := r.db.ExecContext(ctx, query,
		rate.ID,
		rate.FromCurrency,
		rate.ToCurrency,
		rate.Rate,
		rate.EffectiveAt,
		rate.ExpiresAt,
		rate.Source,
		rate.CreatedAt,
	)

	if err != nil {
		return fmt.Errorf("failed to create exchange rate: %w", err)
	}

	return nil
}
