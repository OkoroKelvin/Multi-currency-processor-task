package constants

const (
	ErrFailedToCreateDebit      = "failed to create debit entry: %w"
	ErrFailedToSaveDebit        = "failed to save debit entry: %w"
	ErrFailedToCreateCredit     = "failed to create credit entry: %w"
	ErrFailedToSaveCredit       = "failed to save credit entry: %w"
	ErrFailedToDebit            = "failed to debit source account: %w"
	ErrFailedToCredit           = "failed to credit destination account: %w"
	ErrFailedToGetLedgerEntries = "failed to get ledger entries: %w"
)
