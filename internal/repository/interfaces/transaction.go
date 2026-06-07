package interfaces

import (
	"context"

	"github.com/google/uuid"
	"github.com/marifsulaksono/ewallet-api/internal/model"
)

// LedgerRepository adalah interface untuk repository ledger
type LedgerRepository interface {
	Create(ctx context.Context, ledger *model.LedgerEntry) error
	GetByID(ctx context.Context, id uuid.UUID) (*model.LedgerEntry, error)
	FindAll(ctx context.Context, filter model.LedgerFilter) ([]model.LedgerEntry, int64, error)
}

// TopupRepository adalah interface untuk repository topup
type TopupRepository interface {
	Create(ctx context.Context, topup *model.Topup) error
	GetByID(ctx context.Context, id uuid.UUID) (*model.Topup, error)
}

// PaymentRepository adalah interface untuk repository payment
type PaymentRepository interface {
	Create(ctx context.Context, payment *model.Payment) error
	GetByID(ctx context.Context, id uuid.UUID) (*model.Payment, error)
}

// TransferRepository adalah interface untuk repository transfer
type TransferRepository interface {
	Create(ctx context.Context, transfer *model.Transfer) error
	GetByID(ctx context.Context, id uuid.UUID) (*model.Transfer, error)
}

// IdempotencyRepository adalah interface untuk repository idempotency
type IdempotencyRepository interface {
	Get(ctx context.Context, key string) (*model.IdempotencyKey, error)
	Create(ctx context.Context, entry *model.IdempotencyKey) error
	Update(ctx context.Context, entry *model.IdempotencyKey) error
}

// Transaction adalah interface untuk atomic database transaction
type Transaction interface {
	RunInTransaction(ctx context.Context, fn func(ctx context.Context) error) error
}
