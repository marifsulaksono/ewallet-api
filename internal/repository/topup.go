package repository

import (
	"context"

	"github.com/google/uuid"
	"github.com/marifsulaksono/ewallet-api/internal/model"
	"github.com/marifsulaksono/ewallet-api/internal/pkg/helper"
	"gorm.io/gorm"
)

// topupRepository implements TopupRepository interface
type topupRepository struct {
	db *gorm.DB
}

// NewTopupRepository membuat instance baru topup repository
func NewTopupRepository(db *gorm.DB) *topupRepository {
	return &topupRepository{db: db}
}

// Create membuat topup baru
func (r *topupRepository) Create(ctx context.Context, topup *model.Topup) error {
	return helper.GetDB(ctx, r.db).WithContext(ctx).Create(topup).Error
}

// GetByID mengambil topup berdasarkan ID
func (r *topupRepository) GetByID(ctx context.Context, id uuid.UUID) (*model.Topup, error) {
	var topup model.Topup
	err := helper.GetDB(ctx, r.db).WithContext(ctx).Where("id = ?", id).First(&topup).Error
	if err != nil {
		return nil, err
	}
	return &topup, nil
}
