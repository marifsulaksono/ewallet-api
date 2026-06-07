package interfaces

import (
	"context"

	"github.com/google/uuid"
	"github.com/marifsulaksono/ewallet-api/internal/api/controller/v1/dto"
	"github.com/marifsulaksono/ewallet-api/internal/model"
)

type TransactionService interface {
	Topup(ctx context.Context, userID uuid.UUID, req dto.TopupRequest, idempotencyKey string) (*model.Topup, error)
	Payment(ctx context.Context, userID uuid.UUID, req dto.PaymentRequest, idempotencyKey string) (*model.Payment, error)
	Transfer(ctx context.Context, userID uuid.UUID, req dto.TransferRequest, idempotencyKey string) (*model.Transfer, error)
	ListTransactions(ctx context.Context, userID uuid.UUID, req dto.TransactionHistoryRequest) ([]model.LedgerEntry, int64, error)
	GetTransactionDetail(ctx context.Context, userID uuid.UUID, ledgerID uuid.UUID) (interface{}, error)
}
