package model

import (
	"time"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"
)

// Wallet merepresentasikan wallet milik user
type Wallet struct {
	ID       uuid.UUID       `gorm:"type:char(36);primaryKey" json:"id"`
	UserID   uuid.UUID       `gorm:"type:char(36);index" json:"user_id"`
	Currency string          `gorm:"type:varchar(3);index" json:"currency"`
	Balance  decimal.Decimal `gorm:"type:decimal(20,4)" json:"balance"`
	Status   string          `gorm:"type:varchar(50);default:'ACTIVE'" json:"status"`
	Model    `json:"-"`
}

// TableName spesifies custom table name
func (Wallet) TableName() string {
	return "wallets"
}

// LedgerEntry merepresentasikan entri ledger (audit trail dari setiap transaksi)
type LedgerEntry struct {
	ID            uuid.UUID       `gorm:"type:char(36);primaryKey" json:"id"`
	WalletID      uuid.UUID       `gorm:"type:char(36);index" json:"wallet_id"`
	Type          string          `gorm:"type:varchar(50);index" json:"type"` // DEBIT or CREDIT
	Amount        decimal.Decimal `gorm:"type:decimal(20,4)" json:"amount"`
	BalanceAfter  decimal.Decimal `gorm:"type:decimal(20,4)" json:"balance_after"`
	ReferenceType string          `gorm:"type:varchar(50);index" json:"reference_type"` // TOPUP, PAYMENT, TRANSFER_OUT, TRANSFER_IN
	ReferenceID   *uuid.UUID      `gorm:"type:char(36);index" json:"reference_id"`
	Description   *string         `gorm:"type:text" json:"description"`
	CreatedAt     time.Time       `gorm:"autoCreateTime" json:"created_at"`
}

// TableName spesifies custom table name
func (LedgerEntry) TableName() string {
	return "ledger_entries"
}

// LedgerFilter merepresentasikan parameter filter untuk list ledger
type LedgerFilter struct {
	WalletID      uuid.UUID
	Type          string
	ReferenceType string
	StartDate     *time.Time
	EndDate       *time.Time
	Page          int
	Limit         int
}

// Topup merepresentasikan transaksi top-up (penambahan saldo)
type Topup struct {
	ID       uuid.UUID       `gorm:"type:char(36);primaryKey" json:"id"`
	WalletID uuid.UUID       `gorm:"type:char(36);index" json:"wallet_id"`
	Amount   decimal.Decimal `gorm:"type:decimal(20,4)" json:"amount"`
	Status   string          `gorm:"type:varchar(50);index" json:"status"`
	Model    `json:"-"`
}

// TableName spesifies custom table name
func (Topup) TableName() string {
	return "topups"
}

// Payment merepresentasikan transaksi pembayaran (pengurangan saldo)
type Payment struct {
	ID       uuid.UUID       `gorm:"type:char(36);primaryKey" json:"id"`
	WalletID uuid.UUID       `gorm:"type:char(36);index" json:"wallet_id"`
	Amount   decimal.Decimal `gorm:"type:decimal(20,4)" json:"amount"`
	Status   string          `gorm:"type:varchar(50);index" json:"status"`
	Model    `json:"-"`
}

// TableName spesifies custom table name
func (Payment) TableName() string {
	return "payments"
}

// Transfer merepresentasikan transaksi transfer antar wallet
type Transfer struct {
	ID           uuid.UUID       `gorm:"type:char(36);primaryKey" json:"id"`
	FromWalletID uuid.UUID       `gorm:"type:char(36);index" json:"from_wallet_id"`
	ToWalletID   uuid.UUID       `gorm:"type:char(36);index" json:"to_wallet_id"`
	Amount       decimal.Decimal `gorm:"type:decimal(20,4)" json:"amount"`
	Currency     string          `gorm:"type:varchar(3)" json:"currency"`
	Status       string          `gorm:"type:varchar(50);index" json:"status"`
	Model        `json:"-"`
}

// TableName spesifies custom table name
func (Transfer) TableName() string {
	return "transfers"
}

// IdempotencyKey menyimpan response dari request dengan idempotency key tertentu
type IdempotencyKey struct {
	IdempotencyKey string    `gorm:"column:idempotency_key;type:varchar(255);primaryKey" json:"idempotency_key"`
	ResponseCode   int       `gorm:"type:int" json:"response_code"`
	ResponseBody   *string   `gorm:"type:longtext" json:"response_body"`
	CreatedAt      time.Time `gorm:"autoCreateTime" json:"created_at"`
}

// TableName spesifies custom table name
func (IdempotencyKey) TableName() string {
	return "idempotency_keys"
}
