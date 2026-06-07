package interfaces

import (
	"context"

	"github.com/google/uuid"
	"github.com/marifsulaksono/ewallet-api/internal/api/controller/v1/dto"
	"github.com/marifsulaksono/ewallet-api/internal/model"
)

type WalletService interface {
	CreateWallet(ctx context.Context, userID uuid.UUID, req dto.CreateWalletRequest) (*model.Wallet, error)
	ListWallets(ctx context.Context, userID uuid.UUID, req dto.WalletListRequest) ([]model.Wallet, int64, error)
	GetWalletDetail(ctx context.Context, userID uuid.UUID, walletID uuid.UUID) (*model.Wallet, error)
	UpdateWallet(ctx context.Context, userID uuid.UUID, walletID uuid.UUID, req dto.UpdateWalletRequest) (*model.Wallet, error)
	SuspendWallet(ctx context.Context, userID uuid.UUID, walletID uuid.UUID) (*model.Wallet, error)
	DeleteWallet(ctx context.Context, userID uuid.UUID, walletID uuid.UUID) error
}
