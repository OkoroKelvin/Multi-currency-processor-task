package constants

const (
	ErrInvalidAmount           = "invalid amount: %w"
	ErrPositiveAmount          = "amount must be positive"
	ErrCurrencyMismatchPayment = "amount currency must match source account currency"
	ErrFailedToGetExchangeRate = "failed to get exchange rate: %w"
	ErrNoExchangeRate          = "no exchange rate found for %s to %s"
	ErrFailedToConvert         = "failed to convert amount: %w"
	ErrCurrencyRequired        = "currency is required"
	ErrAmountRequired          = "amount is required"
)
