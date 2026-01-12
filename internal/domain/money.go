package domain

import (
	"fmt"

	"github.com/shopspring/decimal"
)

const (
	ErrInvalidCurrency         = "invalid currency: %s"
	ErrInvalidAmount           = "invalid amount: %w"
	ErrCurrencyMismatchAdd     = "currency mismatch: cannot add %s to %s"
	ErrCurrencyMismatchSub     = "currency mismatch: cannot subtract %s from %s"
	ErrDivisionByZero          = "division by zero"
	ErrCurrencyMismatchCompare = "currency mismatch: cannot compare %s with %s"
	ErrInvalidExchangeRate     = "exchange rate must be positive"
	ErrInvalidSplit            = "cannot split into %d parts"
)

type Money struct {
	amount   decimal.Decimal
	currency Currency
}

func NewMoney(amount decimal.Decimal, currency Currency) (Money, error) {
	if !currency.IsValid() {
		return Money{}, fmt.Errorf(ErrInvalidCurrency, currency)
	}
	return Money{
		amount:   amount.Round(int32(currency.DecimalPlaces())),
		currency: currency,
	}, nil
}

func NewMoneyFromString(amount string, currency Currency) (Money, error) {
	d, err := decimal.NewFromString(amount)
	if err != nil {
		return Money{}, fmt.Errorf(ErrInvalidAmount, err)
	}
	return NewMoney(d, currency)
}

func NewMoneyFromFloat(amount float64, currency Currency) (Money, error) {
	return NewMoney(decimal.NewFromFloat(amount), currency)
}

func MustNewMoney(amount decimal.Decimal, currency Currency) Money {
	m, err := NewMoney(amount, currency)
	if err != nil {
		panic(err)
	}
	return m
}

func Zero(currency Currency) Money {
	return Money{
		amount:   decimal.Zero,
		currency: currency,
	}
}

func (m Money) Amount() decimal.Decimal {
	return m.amount
}

func (m Money) Currency() Currency {
	return m.currency
}

func (m Money) String() string {
	return fmt.Sprintf("%s %s", m.currency.Symbol(), m.amount.StringFixed(int32(m.currency.DecimalPlaces())))
}

func (m Money) IsZero() bool {
	return m.amount.IsZero()
}

func (m Money) IsPositive() bool {
	return m.amount.IsPositive()
}

func (m Money) IsNegative() bool {
	return m.amount.IsNegative()
}

func (m Money) Add(other Money) (Money, error) {
	if m.currency != other.currency {
		return Money{}, fmt.Errorf(ErrCurrencyMismatchAdd, other.currency, m.currency)
	}
	return NewMoney(m.amount.Add(other.amount), m.currency)
}

func (m Money) Subtract(other Money) (Money, error) {
	if m.currency != other.currency {
		return Money{}, fmt.Errorf(ErrCurrencyMismatchSub, other.currency, m.currency)
	}
	return NewMoney(m.amount.Sub(other.amount), m.currency)
}

func (m Money) Multiply(factor decimal.Decimal) (Money, error) {
	return NewMoney(m.amount.Mul(factor), m.currency)
}

func (m Money) Divide(divisor decimal.Decimal) (Money, error) {
	if divisor.IsZero() {
		return Money{}, fmt.Errorf(ErrDivisionByZero)
	}
	return NewMoney(m.amount.Div(divisor), m.currency)
}

func (m Money) Negate() Money {
	return Money{
		amount:   m.amount.Neg(),
		currency: m.currency,
	}
}

func (m Money) Abs() Money {
	return Money{
		amount:   m.amount.Abs(),
		currency: m.currency,
	}
}

func (m Money) Equals(other Money) bool {
	return m.currency == other.currency && m.amount.Equal(other.amount)
}

func (m Money) GreaterThan(other Money) (bool, error) {
	if m.currency != other.currency {
		return false, fmt.Errorf(ErrCurrencyMismatchCompare, m.currency, other.currency)
	}
	return m.amount.GreaterThan(other.amount), nil
}

func (m Money) GreaterThanOrEqual(other Money) (bool, error) {
	if m.currency != other.currency {
		return false, fmt.Errorf(ErrCurrencyMismatchCompare, m.currency, other.currency)
	}
	return m.amount.GreaterThanOrEqual(other.amount), nil
}

func (m Money) LessThan(other Money) (bool, error) {
	if m.currency != other.currency {
		return false, fmt.Errorf(ErrCurrencyMismatchCompare, m.currency, other.currency)
	}
	return m.amount.LessThan(other.amount), nil
}

func (m Money) Convert(targetCurrency Currency, rate decimal.Decimal) (Money, error) {
	if rate.LessThanOrEqual(decimal.Zero) {
		return Money{}, fmt.Errorf(ErrInvalidExchangeRate)
	}
	convertedAmount := m.amount.Mul(rate)
	return NewMoney(convertedAmount, targetCurrency)
}

func (m Money) Split(n int) ([]Money, error) {
	if n <= 0 {
		return nil, fmt.Errorf(ErrInvalidSplit, n)
	}

	divisor := decimal.NewFromInt(int64(n))
	baseAmount := m.amount.Div(divisor).Round(int32(m.currency.DecimalPlaces()))

	totalDistributed := baseAmount.Mul(divisor)
	remainder := m.amount.Sub(totalDistributed)

	parts := make([]Money, n)
	smallestUnit := decimal.New(1, -int32(m.currency.DecimalPlaces()))
	remainingUnits := remainder.Div(smallestUnit).IntPart()

	for i := 0; i < n; i++ {
		amount := baseAmount
		if int64(i) < remainingUnits {
			amount = amount.Add(smallestUnit)
		}
		parts[i] = Money{amount: amount, currency: m.currency}
	}

	return parts, nil
}
