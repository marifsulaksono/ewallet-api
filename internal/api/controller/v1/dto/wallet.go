package dto

import (
	"time"

	"github.com/google/uuid"
	"github.com/marifsulaksono/ewallet-api/internal/model"
	"github.com/shopspring/decimal"
)

// CreateWalletRequest adalah request untuk membuat wallet baru
type CreateWalletRequest struct {
	Currency string `json:"currency" validate:"required,len=3,uppercase"`
}

// UpdateWalletRequest adalah request untuk update wallet
type UpdateWalletRequest struct {
	Status string `json:"status" validate:"required,oneof=ACTIVE SUSPENDED"`
}

// WalletResponse adalah response untuk wallet
type WalletResponse struct {
	ID        uuid.UUID       `json:"id"`
	UserID    uuid.UUID       `json:"user_id"`
	Currency  string          `json:"currency"`
	Balance   decimal.Decimal `json:"balance"`
	Status    string          `json:"status"`
	CreatedAt time.Time       `json:"created_at"`
	UpdatedAt time.Time       `json:"updated_at"`
}

// MapToWalletResponse memetakan model Wallet ke WalletResponse
func MapToWalletResponse(m *model.Wallet) *WalletResponse {
	return &WalletResponse{
		ID:        m.ID,
		UserID:    m.UserID,
		Currency:  m.Currency,
		Balance:   m.Balance,
		Status:    m.Status,
		CreatedAt: m.CreatedAt,
		UpdatedAt: m.UpdatedAt,
	}
}

// WalletListRequest adalah request untuk list wallet dengan pagination
type WalletListRequest struct {
	Page     int    `query:"page" validate:"required,min=1"`
	Limit    int    `query:"limit" validate:"required,min=1,max=100"`
	Currency string `query:"currency"`
	Status   string `query:"status" validate:"omitempty,oneof=ACTIVE SUSPENDED"`
}
