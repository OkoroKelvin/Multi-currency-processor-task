package constants

const (
	ErrAccountNotFound         = "account not found: %s"
	ErrFailedToGetAccount      = "failed to get account: %w"
	ErrSourceAccountNotActive  = "source account is not active"
	ErrDestAccountNotActive    = "destination account is not active"
	ErrSourceNotExternal       = "source account cannot be an external account"
	ErrFailedToGetExternal     = "failed to get external account: %w"
	ErrExternalAccountNotFound = "external account not found: %s"
	ErrDestMustBeExternal      = "destination must be an external account for external transfers"
	ErrSameAccount             = "source and destination accounts cannot be the same"
	ErrFailedToUpdateSource    = "failed to update source account: %w"
	ErrFailedToUpdateDest      = "failed to update destination account: %w"
	ErrInvalidAccountID        = "Invalid account ID"
)
