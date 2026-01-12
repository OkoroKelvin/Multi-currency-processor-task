package domain

import (
	"fmt"
	"strings"
)

type Currency string

const (
	CurrencyUSD Currency = "USD"
	CurrencyEUR Currency = "EUR"
	CurrencyGBP Currency = "GBP"
)

func AllCurrencies() []Currency {
	return []Currency{CurrencyUSD, CurrencyEUR, CurrencyGBP}
}

func ParseCurrency(s string) (Currency, error) {
	normalized := Currency(strings.ToUpper(strings.TrimSpace(s)))
	if !normalized.IsValid() {
		return "", fmt.Errorf("invalid currency: %s (supported: USD, EUR, GBP)", s)
	}
	return normalized, nil
}

func (c Currency) IsValid() bool {
	switch c {
	case CurrencyUSD, CurrencyEUR, CurrencyGBP:
		return true
	default:
		return false
	}
}

func (c Currency) String() string {
	return string(c)
}

func (c Currency) Symbol() string {
	switch c {
	case CurrencyUSD:
		return "$"
	case CurrencyEUR:
		return "€"
	case CurrencyGBP:
		return "£"
	default:
		return string(c)
	}
}

func (c Currency) DecimalPlaces() int {
	return 2
}

type CurrencyInfo struct {
	Code          Currency `json:"code"`
	Name          string   `json:"name"`
	Symbol        string   `json:"symbol"`
	DecimalPlaces int      `json:"decimal_places"`
}

func GetCurrencyInfo(c Currency) CurrencyInfo {
	info := CurrencyInfo{
		Code:          c,
		Symbol:        c.Symbol(),
		DecimalPlaces: c.DecimalPlaces(),
	}

	switch c {
	case CurrencyUSD:
		info.Name = "United States Dollar"
	case CurrencyEUR:
		info.Name = "Euro"
	case CurrencyGBP:
		info.Name = "British Pound Sterling"
	default:
		info.Name = "Unknown Currency"
	}

	return info
}
