package constants

const (
	ErrFailedToGetTransaction    = "failed to get existing transaction: %w"
	ErrFailedToStartInternalTx   = "failed to start transaction: %w"
	ErrFailedToCommitTx          = "failed to commit transaction: %w"
	ErrFailedToCreateTransaction = "failed to create transaction: %w"
	ErrFailedToSaveTransaction   = "failed to save transaction: %w"
	ErrFailedToCompleteTx        = "failed to complete transaction: %w"
	ErrFailedToUpdateTx          = "failed to update transaction: %w"
	ErrInvalidTransactionID      = "Invalid transaction ID"
	ErrTransactionNotFound       = "Transaction not found"
)
