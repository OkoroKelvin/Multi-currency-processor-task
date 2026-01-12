package unit

import (
	"testing"

	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/user/multi-currency-processor/internal/domain"
)

func TestNewMoney(t *testing.T) {
	tests := []struct {
		name      string
		amount    decimal.Decimal
		currency  domain.Currency
		expectErr bool
	}{
		{
			name:      "valid USD money",
			amount:    decimal.NewFromFloat(100.50),
			currency:  domain.CurrencyUSD,
			expectErr: false,
		},
		{
			name:      "valid EUR money",
			amount:    decimal.NewFromFloat(250.00),
			currency:  domain.CurrencyEUR,
			expectErr: false,
		},
		{
			name:      "valid GBP money",
			amount:    decimal.NewFromFloat(75.25),
			currency:  domain.CurrencyGBP,
			expectErr: false,
		},
		{
			name:      "zero amount is valid",
			amount:    decimal.Zero,
			currency:  domain.CurrencyUSD,
			expectErr: false,
		},
		{
			name:      "negative amount is valid",
			amount:    decimal.NewFromFloat(-50.00),
			currency:  domain.CurrencyUSD,
			expectErr: false,
		},
		{
			name:      "invalid currency",
			amount:    decimal.NewFromFloat(100.00),
			currency:  domain.Currency("XYZ"),
			expectErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			money, err := domain.NewMoney(tt.amount, tt.currency)
			if tt.expectErr {
				assert.Error(t, err)
			} else {
				require.NoError(t, err)
				assert.True(t, money.Amount().Equal(tt.amount.Round(2)))
				assert.Equal(t, tt.currency, money.Currency())
			}
		})
	}
}

func TestNewMoneyFromString(t *testing.T) {
	tests := []struct {
		name           string
		amount         string
		currency       domain.Currency
		expectedAmount string
		expectErr      bool
	}{
		{
			name:           "valid amount string",
			amount:         "100.50",
			currency:       domain.CurrencyUSD,
			expectedAmount: "100.50",
			expectErr:      false,
		},
		{
			name:           "rounds to 2 decimal places",
			amount:         "100.555",
			currency:       domain.CurrencyUSD,
			expectedAmount: "100.56",
			expectErr:      false,
		},
		{
			name:      "invalid amount string",
			amount:    "not-a-number",
			currency:  domain.CurrencyUSD,
			expectErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			money, err := domain.NewMoneyFromString(tt.amount, tt.currency)
			if tt.expectErr {
				assert.Error(t, err)
			} else {
				require.NoError(t, err)
				expected, _ := decimal.NewFromString(tt.expectedAmount)
				assert.True(t, money.Amount().Equal(expected))
			}
		})
	}
}

func TestMoneyAdd(t *testing.T) {
	money1, _ := domain.NewMoneyFromString("100.00", domain.CurrencyUSD)
	money2, _ := domain.NewMoneyFromString("50.50", domain.CurrencyUSD)
	moneyEUR, _ := domain.NewMoneyFromString("75.00", domain.CurrencyEUR)

	t.Run("add same currency", func(t *testing.T) {
		result, err := money1.Add(money2)
		require.NoError(t, err)

		expected, _ := decimal.NewFromString("150.50")
		assert.True(t, result.Amount().Equal(expected))
		assert.Equal(t, domain.CurrencyUSD, result.Currency())
	})

	t.Run("add different currencies fails", func(t *testing.T) {
		_, err := money1.Add(moneyEUR)
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "currency mismatch")
	})
}

func TestMoneySubtract(t *testing.T) {
	money1, _ := domain.NewMoneyFromString("100.00", domain.CurrencyUSD)
	money2, _ := domain.NewMoneyFromString("30.00", domain.CurrencyUSD)

	t.Run("subtract same currency", func(t *testing.T) {
		result, err := money1.Subtract(money2)
		require.NoError(t, err)

		expected, _ := decimal.NewFromString("70.00")
		assert.True(t, result.Amount().Equal(expected))
	})

	t.Run("subtract resulting in negative", func(t *testing.T) {
		result, err := money2.Subtract(money1)
		require.NoError(t, err)

		expected, _ := decimal.NewFromString("-70.00")
		assert.True(t, result.Amount().Equal(expected))
		assert.True(t, result.IsNegative())
	})
}

func TestMoneyMultiply(t *testing.T) {
	money, _ := domain.NewMoneyFromString("100.00", domain.CurrencyUSD)

	t.Run("multiply by factor", func(t *testing.T) {
		result, err := money.Multiply(decimal.NewFromFloat(1.5))
		require.NoError(t, err)

		expected, _ := decimal.NewFromString("150.00")
		assert.True(t, result.Amount().Equal(expected))
	})

	t.Run("multiply by zero", func(t *testing.T) {
		result, err := money.Multiply(decimal.Zero)
		require.NoError(t, err)
		assert.True(t, result.IsZero())
	})
}

func TestMoneyConvert(t *testing.T) {
	usdMoney, _ := domain.NewMoneyFromString("100.00", domain.CurrencyUSD)

	t.Run("convert USD to EUR", func(t *testing.T) {
		rate := decimal.NewFromFloat(0.92)
		result, err := usdMoney.Convert(domain.CurrencyEUR, rate)
		require.NoError(t, err)

		expected, _ := decimal.NewFromString("92.00")
		assert.True(t, result.Amount().Equal(expected))
		assert.Equal(t, domain.CurrencyEUR, result.Currency())
	})

	t.Run("convert with zero rate fails", func(t *testing.T) {
		_, err := usdMoney.Convert(domain.CurrencyEUR, decimal.Zero)
		assert.Error(t, err)
	})

	t.Run("convert with negative rate fails", func(t *testing.T) {
		_, err := usdMoney.Convert(domain.CurrencyEUR, decimal.NewFromFloat(-1.0))
		assert.Error(t, err)
	})
}

func TestMoneySplit(t *testing.T) {
	t.Run("split evenly", func(t *testing.T) {
		money, _ := domain.NewMoneyFromString("100.00", domain.CurrencyUSD)
		parts, err := money.Split(4)
		require.NoError(t, err)

		assert.Len(t, parts, 4)
		for _, part := range parts {
			expected, _ := decimal.NewFromString("25.00")
			assert.True(t, part.Amount().Equal(expected))
		}
	})

	t.Run("split with remainder", func(t *testing.T) {
		money, _ := domain.NewMoneyFromString("100.00", domain.CurrencyUSD)
		parts, err := money.Split(3)
		require.NoError(t, err)

		assert.Len(t, parts, 3)

		total := decimal.Zero
		for _, part := range parts {
			total = total.Add(part.Amount())
		}
		assert.True(t, total.Equal(money.Amount()))
	})

	t.Run("split into zero parts fails", func(t *testing.T) {
		money, _ := domain.NewMoneyFromString("100.00", domain.CurrencyUSD)
		_, err := money.Split(0)
		assert.Error(t, err)
	})
}

func TestMoneyComparisons(t *testing.T) {
	money100, _ := domain.NewMoneyFromString("100.00", domain.CurrencyUSD)
	money50, _ := domain.NewMoneyFromString("50.00", domain.CurrencyUSD)
	money100b, _ := domain.NewMoneyFromString("100.00", domain.CurrencyUSD)
	moneyEUR, _ := domain.NewMoneyFromString("100.00", domain.CurrencyEUR)

	t.Run("equals", func(t *testing.T) {
		assert.True(t, money100.Equals(money100b))
		assert.False(t, money100.Equals(money50))
		assert.False(t, money100.Equals(moneyEUR))
	})

	t.Run("greater than", func(t *testing.T) {
		result, err := money100.GreaterThan(money50)
		require.NoError(t, err)
		assert.True(t, result)

		result, err = money50.GreaterThan(money100)
		require.NoError(t, err)
		assert.False(t, result)
	})

	t.Run("greater than different currency fails", func(t *testing.T) {
		_, err := money100.GreaterThan(moneyEUR)
		assert.Error(t, err)
	})

	t.Run("less than", func(t *testing.T) {
		result, err := money50.LessThan(money100)
		require.NoError(t, err)
		assert.True(t, result)
	})
}

func TestMoneyString(t *testing.T) {
	tests := []struct {
		amount   string
		currency domain.Currency
		expected string
	}{
		{"100.00", domain.CurrencyUSD, "$ 100.00"},
		{"50.50", domain.CurrencyEUR, "€ 50.50"},
		{"75.25", domain.CurrencyGBP, "£ 75.25"},
	}

	for _, tt := range tests {
		t.Run(tt.expected, func(t *testing.T) {
			money, _ := domain.NewMoneyFromString(tt.amount, tt.currency)
			assert.Equal(t, tt.expected, money.String())
		})
	}
}

func TestMoneyImmutability(t *testing.T) {
	original, _ := domain.NewMoneyFromString("100.00", domain.CurrencyUSD)
	toAdd, _ := domain.NewMoneyFromString("50.00", domain.CurrencyUSD)

	result, _ := original.Add(toAdd)

	originalExpected, _ := decimal.NewFromString("100.00")
	assert.True(t, original.Amount().Equal(originalExpected))

	resultExpected, _ := decimal.NewFromString("150.00")
	assert.True(t, result.Amount().Equal(resultExpected))
}
