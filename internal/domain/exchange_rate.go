package domain

import (
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"
)

type ExchangeRate struct {
	ID           uuid.UUID
	FromCurrency Currency
	ToCurrency   Currency
	Rate         decimal.Decimal
	EffectiveAt  time.Time
	ExpiresAt    *time.Time
	Source       string
	CreatedAt    time.Time
}

func NewExchangeRate(from, to Currency, rate decimal.Decimal, source string) (*ExchangeRate, error) {
	if !from.IsValid() {
		return nil, fmt.Errorf("invalid from currency: %s", from)
	}
	if !to.IsValid() {
		return nil, fmt.Errorf("invalid to currency: %s", to)
	}
	if rate.LessThanOrEqual(decimal.Zero) {
		return nil, fmt.Errorf("exchange rate must be positive")
	}

	now := time.Now().UTC()
	return &ExchangeRate{
		ID:           uuid.New(),
		FromCurrency: from,
		ToCurrency:   to,
		Rate:         rate,
		EffectiveAt:  now,
		Source:       source,
		CreatedAt:    now,
	}, nil
}

func (e *ExchangeRate) Convert(amount Money) (Money, error) {
	if amount.Currency() != e.FromCurrency {
		return Money{}, fmt.Errorf("amount currency %s does not match rate from currency %s",
			amount.Currency(), e.FromCurrency)
	}

	return amount.Convert(e.ToCurrency, e.Rate)
}

func (e *ExchangeRate) IsExpired() bool {
	if e.ExpiresAt == nil {
		return false
	}
	return time.Now().UTC().After(*e.ExpiresAt)
}

func (e *ExchangeRate) Inverse() (*ExchangeRate, error) {
	if e.Rate.IsZero() {
		return nil, fmt.Errorf("cannot invert zero rate")
	}

	inverseRate := decimal.NewFromInt(1).Div(e.Rate)

	return &ExchangeRate{
		ID:           uuid.New(),
		FromCurrency: e.ToCurrency,
		ToCurrency:   e.FromCurrency,
		Rate:         inverseRate,
		EffectiveAt:  e.EffectiveAt,
		ExpiresAt:    e.ExpiresAt,
		Source:       e.Source + "_inverse",
		CreatedAt:    time.Now().UTC(),
	}, nil
}
