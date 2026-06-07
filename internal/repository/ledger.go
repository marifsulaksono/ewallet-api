package repository

import (
	"context"

	"github.com/google/uuid"
	"github.com/marifsulaksono/ewallet-api/internal/model"
	"github.com/marifsulaksono/ewallet-api/internal/pkg/helper"
	"gorm.io/gorm"
)

// ledgerRepository implements LedgerRepository interface
type ledgerRepository struct {
	db *gorm.DB
}

// NewLedgerRepository membuat instance baru ledger repository
func NewLedgerRepository(db *gorm.DB) *ledgerRepository {
	return &ledgerRepository{db: db}
}

// Create membuat ledger entry baru
func (r *ledgerRepository) Create(ctx context.Context, ledger *model.LedgerEntry) error {
	return helper.GetDB(ctx, r.db).WithContext(ctx).Create(ledger).Error
}

// GetByID mengambil ledger berdasarkan ID
func (r *ledgerRepository) GetByID(ctx context.Context, id uuid.UUID) (*model.LedgerEntry, error) {
	var ledger model.LedgerEntry
	err := helper.GetDB(ctx, r.db).WithContext(ctx).Where("id = ?", id).First(&ledger).Error
	if err != nil {
		return nil, err
	}
	return &ledger, nil
}

// FindAll mengambil semua ledger dengan filter dan pagination menggunakan LedgerFilter struct
func (r *ledgerRepository) FindAll(ctx context.Context, filter model.LedgerFilter) ([]model.LedgerEntry, int64, error) {
	var ledgers []model.LedgerEntry
	var total int64

	db := helper.GetDB(ctx, r.db).WithContext(ctx)
	query := db.Where("wallet_id = ?", filter.WalletID)

	// Apply filters from struct
	if filter.Type != "" {
		query = query.Where("type = ?", filter.Type)
	}
	if filter.ReferenceType != "" {
		query = query.Where("reference_type = ?", filter.ReferenceType)
	}
	if filter.StartDate != nil {
		query = query.Where("created_at >= ?", filter.StartDate)
	}
	if filter.EndDate != nil {
		query = query.Where("created_at <= ?", filter.EndDate)
	}

	// Count total
	err := query.Model(&model.LedgerEntry{}).Count(&total).Error
	if err != nil {
		return nil, 0, err
	}

	// Get data dengan pagination
	offset := (filter.Page - 1) * filter.Limit
	err = query.
		Offset(offset).
		Limit(filter.Limit).
		Order("created_at DESC").
		Find(&ledgers).Error
	if err != nil {
		return nil, 0, err
	}

	return ledgers, total, nil
}
