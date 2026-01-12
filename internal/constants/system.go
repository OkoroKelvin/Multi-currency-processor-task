package constants

const (
	ErrFailedToStoreIdempotency = "failed to store idempotency key: %w"
	ErrFailedToCheckIdempotency = "failed to check idempotency: %w"
	ErrIdempotencyKeyReused     = "idempotency key reused with different request parameters"

	ErrFailedToGetAffectedRows = "failed to get affected rows: %w"
	ErrOptimisticLock          = "optimistic lock failure: account was modified by another transaction"
	ErrFailedToScanTransaction = "failed to scan transaction: %w"

	ErrIdempotencyKeyRequired    = "idempotency_key is required"
	ErrInvalidRequestBody        = "Invalid request body: "
	ErrValidationFailed          = "Validation failed"
	ErrUserNotFound              = "user not found: %s"
	ErrUserIDRequired            = "user_id is required"
	ErrUserIDUUID                = "user_id must be a valid UUID"
	ErrAccountNumberRequired     = "account_number is required"
	ErrFromAccountRequired       = "from_account_id is required"
	ErrToAccountRequired         = "to_account_id is required"
	ErrFromAccountUUID           = "from_account_id must be a valid UUID"
	ErrToAccountUUID             = "to_account_id must be a valid UUID"
	ErrAccountTypeRequired       = "account_type is required"
	ErrExternalBankCodeRequired  = "external_bank_code is required"
	ErrExternalAccNumberRequired = "external_account_number is required"
	ErrExternalAccNameRequired   = "external_account_name is required"
)
