package dto

import (
	"time"

	"github.com/google/uuid"
	"github.com/marifsulaksono/ewallet-api/internal/model"
	"github.com/marifsulaksono/ewallet-api/internal/pkg/helper"
	"github.com/shopspring/decimal"
)

// TopupRequest adalah request untuk melakukan topup
type TopupRequest struct {
	WalletID uuid.UUID       `json:"wallet_id" validate:"required"`
	Amount   decimal.Decimal `json:"amount" validate:"required,gt=0"`
}

// TopupResponse adalah response dari topup
type TopupResponse struct {
	ID        uuid.UUID       `json:"id"`
	WalletID  uuid.UUID       `json:"wallet_id"`
	Amount    decimal.Decimal `json:"amount"`
	Status    string          `json:"status"`
	CreatedAt time.Time       `json:"created_at"`
}

func MapToTopupResponse(m *model.Topup) *TopupResponse {
	return &TopupResponse{
		ID:        m.ID,
		WalletID:  m.WalletID,
		Amount:    m.Amount,
		Status:    m.Status,
		CreatedAt: m.CreatedAt,
	}
}

// PaymentRequest adalah request untuk melakukan payment
type PaymentRequest struct {
	WalletID  uuid.UUID       `json:"wallet_id" validate:"required"`
	Amount    decimal.Decimal `json:"amount" validate:"required,gt=0"`
	Reference string          `json:"reference" validate:"required"`
}

// PaymentResponse adalah response dari payment
type PaymentResponse struct {
	ID        uuid.UUID       `json:"id"`
	WalletID  uuid.UUID       `json:"wallet_id"`
	Amount    decimal.Decimal `json:"amount"`
	Status    string          `json:"status"`
	Reference string          `json:"reference"`
	CreatedAt time.Time       `json:"created_at"`
}

func MapToPaymentResponse(m *model.Payment, reference string) *PaymentResponse {
	return &PaymentResponse{
		ID:        m.ID,
		WalletID:  m.WalletID,
		Amount:    m.Amount,
		Status:    m.Status,
		Reference: reference,
		CreatedAt: m.CreatedAt,
	}
}

// TransferRequest adalah request untuk melakukan transfer
type TransferRequest struct {
	FromWalletID uuid.UUID       `json:"from_wallet_id" validate:"required"`
	ToWalletID   uuid.UUID       `json:"to_wallet_id" validate:"required"`
	Amount       decimal.Decimal `json:"amount" validate:"required,gt=0"`
	Description  string          `json:"description" validate:"omitempty,max=500"`
}

// TransferResponse adalah response dari transfer
type TransferResponse struct {
	ID           uuid.UUID       `json:"id"`
	FromWalletID uuid.UUID       `json:"from_wallet_id"`
	ToWalletID   uuid.UUID       `json:"to_wallet_id"`
	Amount       decimal.Decimal `json:"amount"`
	Currency     string          `json:"currency"`
	Status       string          `json:"status"`
	CreatedAt    time.Time       `json:"created_at"`
}

func MapToTransferResponse(m *model.Transfer) *TransferResponse {
	return &TransferResponse{
		ID:           m.ID,
		FromWalletID: m.FromWalletID,
		ToWalletID:   m.ToWalletID,
		Amount:       m.Amount,
		Currency:     m.Currency,
		Status:       m.Status,
		CreatedAt:    m.CreatedAt,
	}
}

// LedgerResponse adalah response untuk ledger entry
type LedgerResponse struct {
	ID            uuid.UUID       `json:"id"`
	WalletID      uuid.UUID       `json:"wallet_id"`
	Type          string          `json:"type"` // DEBIT or CREDIT
	Amount        decimal.Decimal `json:"amount"`
	BalanceAfter  decimal.Decimal `json:"balance_after"`
	ReferenceType string          `json:"reference_type"`
	ReferenceID   *uuid.UUID      `json:"reference_id"`
	Description   *string         `json:"description"`
	CreatedAt     time.Time       `json:"created_at"`
}

func MapToLedgerResponse(m *model.LedgerEntry) *LedgerResponse {
	return &LedgerResponse{
		ID:            m.ID,
		WalletID:      m.WalletID,
		Type:          m.Type,
		Amount:        m.Amount,
		BalanceAfter:  m.BalanceAfter,
		ReferenceType: m.ReferenceType,
		ReferenceID:   m.ReferenceID,
		Description:   m.Description,
		CreatedAt:     m.CreatedAt,
	}
}

// TransactionHistoryRequest adalah request untuk list transaction history
type TransactionHistoryRequest struct {
	WalletID      uuid.UUID `query:"wallet_id" validate:"required"`
	Page          int       `query:"page" validate:"required,min=1"`
	Limit         int       `query:"limit" validate:"required,min=1,max=100"`
	Type          string    `query:"type" validate:"omitempty,oneof=DEBIT CREDIT"`
	ReferenceType string    `query:"reference_type" validate:"omitempty,oneof=TOPUP PAYMENT TRANSFER_OUT TRANSFER_IN"`
	StartDate     *int64    `query:"start_date"`
	EndDate       *int64    `query:"end_date"`
}

func (r *TransactionHistoryRequest) ParseToFilter() model.LedgerFilter {
	filter := model.LedgerFilter{
		WalletID:      r.WalletID,
		Type:          r.Type,
		ReferenceType: r.ReferenceType,
		Page:          r.Page,
		Limit:         r.Limit,
	}
	if r.StartDate != nil {
		t := time.Unix(*r.StartDate, 0)
		filter.StartDate = &t
	}
	if r.EndDate != nil {
		t := time.Unix(*r.EndDate, 0)
		filter.EndDate = &t
	}
	return filter
}

// TransactionHistoryResponse adalah response untuk list transaction history
type TransactionHistoryResponse struct {
	Data       []LedgerResponse `json:"data"`
	Pagination helper.Metadata  `json:"pagination"`
}
