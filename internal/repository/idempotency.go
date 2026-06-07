package repository

import (
	"context"

	"github.com/marifsulaksono/ewallet-api/internal/model"
	"github.com/marifsulaksono/ewallet-api/internal/pkg/helper"
	"gorm.io/gorm"
)

// idempotencyRepository implements IdempotencyRepository interface
type idempotencyRepository struct {
	db *gorm.DB
}

// NewIdempotencyRepository membuat instance baru idempotency repository
func NewIdempotencyRepository(db *gorm.DB) *idempotencyRepository {
	return &idempotencyRepository{db: db}
}

// Get mengambil idempotency key
func (r *idempotencyRepository) Get(ctx context.Context, key string) (*model.IdempotencyKey, error) {
	var idempotency model.IdempotencyKey
	err := helper.GetDB(ctx, r.db).WithContext(ctx).Where("idempotency_key = ?", key).First(&idempotency).Error
	if err != nil {
		return nil, err
	}
	return &idempotency, nil
}

// Create menyimpan idempotency key baru (register)
func (r *idempotencyRepository) Create(ctx context.Context, entry *model.IdempotencyKey) error {
	return helper.GetDB(ctx, r.db).WithContext(ctx).Create(entry).Error
}

// Update memperbarui data response pada idempotency key yang sudah ada
func (r *idempotencyRepository) Update(ctx context.Context, entry *model.IdempotencyKey) error {
	return helper.GetDB(ctx, r.db).WithContext(ctx).
		Model(&model.IdempotencyKey{}).
		Where("idempotency_key = ?", entry.IdempotencyKey).
		Updates(map[string]interface{}{
			"response_code": entry.ResponseCode,
			"response_body": entry.ResponseBody,
		}).Error
}
