package constants

const (
	DEFAULT_ROLE = "User"

	// Wallet Status
	WalletStatusActive    = "ACTIVE"
	WalletStatusSuspended = "SUSPENDED"

	// Ledger Types
	LedgerTypeDebit  = "DEBIT"
	LedgerTypeCredit = "CREDIT"

	// Reference Types
	ReferenceTypeTopup       = "TOPUP"
	ReferenceTypePayment     = "PAYMENT"
	ReferenceTypeTransferOut = "TRANSFER_OUT"
	ReferenceTypeTransferIn  = "TRANSFER_IN"

	// Transaction Status
	TransactionStatusSuccess   = "SUCCESS"
	TransactionStatusFailed    = "FAILED"
	TransactionStatusCancelled = "CANCELLED"
)
