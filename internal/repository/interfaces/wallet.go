package interfaces

import (
	"context"

	"github.com/google/uuid"
	"github.com/marifsulaksono/ewallet-api/internal/model"
	"github.com/shopspring/decimal"
)

// WalletRepository adalah interface untuk repository wallet
type WalletRepository interface {
	Create(ctx context.Context, wallet *model.Wallet) error
	GetByID(ctx context.Context, id uuid.UUID) (*model.Wallet, error)
	GetByIDForUpdate(ctx context.Context, id uuid.UUID) (*model.Wallet, error)
	GetByUserIDAndCurrency(ctx context.Context, userID uuid.UUID, currency string) (*model.Wallet, error)
	GetAllByUserID(ctx context.Context, userID uuid.UUID, page, limit int) ([]model.Wallet, int64, error)
	Update(ctx context.Context, wallet *model.Wallet) error
	UpdateBalance(ctx context.Context, id uuid.UUID, amount decimal.Decimal) error
	Delete(ctx context.Context, id uuid.UUID) error
}
