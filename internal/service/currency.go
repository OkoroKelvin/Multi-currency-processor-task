package service

import (
	"context"
	"fmt"

	"github.com/user/multi-currency-processor/internal/constants"

	"github.com/shopspring/decimal"

	"github.com/user/multi-currency-processor/internal/domain"
	"github.com/user/multi-currency-processor/internal/repository"
)

type CurrencyService struct {
	exchangeRateRepo repository.ExchangeRateRepository
}

func NewCurrencyService(exchangeRateRepo repository.ExchangeRateRepository) *CurrencyService {
	return &CurrencyService{
		exchangeRateRepo: exchangeRateRepo,
	}
}

type ConversionResult struct {
	OriginalAmount  domain.Money
	ConvertedAmount domain.Money
	ExchangeRate    decimal.Decimal
	InverseRate     decimal.Decimal
}

func (s *CurrencyService) Convert(ctx context.Context, amount domain.Money, targetCurrency domain.Currency) (*ConversionResult, error) {
	if amount.Currency() == targetCurrency {
		return &ConversionResult{
			OriginalAmount:  amount,
			ConvertedAmount: amount,
			ExchangeRate:    decimal.NewFromInt(1),
			InverseRate:     decimal.NewFromInt(1),
		}, nil
	}

	rate, err := s.exchangeRateRepo.GetRate(ctx, amount.Currency(), targetCurrency)
	if err != nil {
		return nil, fmt.Errorf(constants.ErrFailedToGetExchangeRate, err)
	}
	if rate == nil {
		return nil, fmt.Errorf(constants.ErrNoExchangeRate, amount.Currency(), targetCurrency)
	}

	converted, err := rate.Convert(amount)
	if err != nil {
		return nil, fmt.Errorf(constants.ErrFailedToConvert, err)
	}

	inverseRate := decimal.NewFromInt(1).Div(rate.Rate)

	return &ConversionResult{
		OriginalAmount:  amount,
		ConvertedAmount: converted,
		ExchangeRate:    rate.Rate,
		InverseRate:     inverseRate,
	}, nil
}

func (s *CurrencyService) GetExchangeRate(ctx context.Context, from, to domain.Currency) (*domain.ExchangeRate, error) {
	if from == to {
		return &domain.ExchangeRate{
			FromCurrency: from,
			ToCurrency:   to,
			Rate:         decimal.NewFromInt(1),
			Source:       "identity",
		}, nil
	}

	rate, err := s.exchangeRateRepo.GetRate(ctx, from, to)
	if err != nil {
		return nil, fmt.Errorf(constants.ErrFailedToGetExchangeRate, err)
	}
	if rate == nil {
		return nil, fmt.Errorf(constants.ErrNoExchangeRate, from, to)
	}

	return rate, nil
}

func (s *CurrencyService) GetAllExchangeRates(ctx context.Context) ([]*domain.ExchangeRate, error) {
	return s.exchangeRateRepo.GetAllRates(ctx)
}

func (s *CurrencyService) GetSupportedCurrencies() []domain.CurrencyInfo {
	currencies := domain.AllCurrencies()
	info := make([]domain.CurrencyInfo, len(currencies))
	for i, c := range currencies {
		info[i] = domain.GetCurrencyInfo(c)
	}
	return info
}
