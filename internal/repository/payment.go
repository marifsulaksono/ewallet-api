package repository

import (
	"context"

	"github.com/google/uuid"
	"github.com/marifsulaksono/ewallet-api/internal/model"
	"github.com/marifsulaksono/ewallet-api/internal/pkg/helper"
	"gorm.io/gorm"
)

// paymentRepository implements PaymentRepository interface
type paymentRepository struct {
	db *gorm.DB
}

// NewPaymentRepository membuat instance baru payment repository
func NewPaymentRepository(db *gorm.DB) *paymentRepository {
	return &paymentRepository{db: db}
}

// Create membuat payment baru
func (r *paymentRepository) Create(ctx context.Context, payment *model.Payment) error {
	return helper.GetDB(ctx, r.db).WithContext(ctx).Create(payment).Error
}

// GetByID mengambil payment berdasarkan ID
func (r *paymentRepository) GetByID(ctx context.Context, id uuid.UUID) (*model.Payment, error) {
	var payment model.Payment
	err := helper.GetDB(ctx, r.db).WithContext(ctx).Where("id = ?", id).First(&payment).Error
	if err != nil {
		return nil, err
	}
	return &payment, nil
}
