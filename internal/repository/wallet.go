package repository

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/marifsulaksono/ewallet-api/internal/model"
	"github.com/marifsulaksono/ewallet-api/internal/pkg/helper"
	"github.com/shopspring/decimal"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// walletRepository implements WalletRepository interface
type walletRepository struct {
	db *gorm.DB
}

// NewWalletRepository membuat instance baru wallet repository
func NewWalletRepository(db *gorm.DB) *walletRepository {
	return &walletRepository{db: db}
}

// Create membuat wallet baru
func (r *walletRepository) Create(ctx context.Context, wallet *model.Wallet) error {
	return helper.GetDB(ctx, r.db).WithContext(ctx).Create(wallet).Error
}

// GetByID mengambil wallet berdasarkan ID
func (r *walletRepository) GetByID(ctx context.Context, id uuid.UUID) (*model.Wallet, error) {
	var wallet model.Wallet
	err := helper.GetDB(ctx, r.db).WithContext(ctx).
		Where("id = ? AND deleted_at IS NULL", id).
		First(&wallet).Error
	if err != nil {
		return nil, err
	}
	return &wallet, nil
}

// GetByIDForUpdate mengambil wallet dengan lock (SELECT FOR UPDATE)
func (r *walletRepository) GetByIDForUpdate(ctx context.Context, id uuid.UUID) (*model.Wallet, error) {
	var wallet model.Wallet
	err := helper.GetDB(ctx, r.db).WithContext(ctx).
		Clauses(clause.Locking{Strength: "UPDATE"}).
		Where("id = ? AND deleted_at IS NULL", id).
		First(&wallet).Error
	if err != nil {
		return nil, err
	}
	return &wallet, nil
}

// GetByUserIDAndCurrency mengambil wallet berdasarkan user ID dan currency
func (r *walletRepository) GetByUserIDAndCurrency(ctx context.Context, userID uuid.UUID, currency string) (*model.Wallet, error) {
	var wallet model.Wallet
	err := helper.GetDB(ctx, r.db).WithContext(ctx).
		Where("user_id = ? AND currency = ? AND deleted_at IS NULL", userID, currency).
		First(&wallet).Error
	if err != nil {
		return nil, err
	}
	return &wallet, nil
}

// GetAllByUserID mengambil semua wallet milik user dengan pagination
func (r *walletRepository) GetAllByUserID(ctx context.Context, userID uuid.UUID, page, limit int) ([]model.Wallet, int64, error) {
	var wallets []model.Wallet
	var total int64

	db := helper.GetDB(ctx, r.db).WithContext(ctx)

	// Count total
	err := db.Model(&model.Wallet{}).
		Where("user_id = ? AND deleted_at IS NULL", userID).
		Count(&total).Error
	if err != nil {
		return nil, 0, err
	}

	// Get data dengan pagination
	offset := (page - 1) * limit
	err = db.Where("user_id = ? AND deleted_at IS NULL", userID).
		Offset(offset).
		Limit(limit).
		Order("created_at DESC").
		Find(&wallets).Error
	if err != nil {
		return nil, 0, err
	}

	return wallets, total, nil
}

// Update update wallet
func (r *walletRepository) Update(ctx context.Context, wallet *model.Wallet) error {
	return helper.GetDB(ctx, r.db).WithContext(ctx).
		Model(wallet).
		Updates(wallet).Error
}

// UpdateBalance update balance wallet secara atomic
func (r *walletRepository) UpdateBalance(ctx context.Context, id uuid.UUID, amount decimal.Decimal) error {
	return helper.GetDB(ctx, r.db).WithContext(ctx).
		Model(&model.Wallet{}).
		Where("id = ?", id).
		Update("balance", gorm.Expr("balance + ?", amount.String())).Error
}

// Delete soft delete wallet
func (r *walletRepository) Delete(ctx context.Context, id uuid.UUID) error {
	return helper.GetDB(ctx, r.db).WithContext(ctx).
		Model(&model.Wallet{}).
		Where("id = ?", id).
		Update("deleted_at", time.Now()).Error
}
