package repository

import (
	"context"

	"github.com/google/uuid"
	"github.com/marifsulaksono/ewallet-api/internal/model"
	"github.com/marifsulaksono/ewallet-api/internal/pkg/helper"
	"gorm.io/gorm"
)

// transferRepository implements TransferRepository interface
type transferRepository struct {
	db *gorm.DB
}

// NewTransferRepository membuat instance baru transfer repository
func NewTransferRepository(db *gorm.DB) *transferRepository {
	return &transferRepository{db: db}
}

// Create membuat transfer baru
func (r *transferRepository) Create(ctx context.Context, transfer *model.Transfer) error {
	return helper.GetDB(ctx, r.db).WithContext(ctx).Create(transfer).Error
}

// GetByID mengambil transfer berdasarkan ID
func (r *transferRepository) GetByID(ctx context.Context, id uuid.UUID) (*model.Transfer, error) {
	var transfer model.Transfer
	err := helper.GetDB(ctx, r.db).WithContext(ctx).Where("id = ?", id).First(&transfer).Error
	if err != nil {
		return nil, err
	}
	return &transfer, nil
}
