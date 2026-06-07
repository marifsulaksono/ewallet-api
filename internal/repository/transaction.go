package repository

import (
	"context"

	"github.com/marifsulaksono/ewallet-api/internal/pkg/helper"
	"gorm.io/gorm"
)

// TransactionManager menghandle atomic transactions
type TransactionManager struct {
	db *gorm.DB
}

// NewTransactionManager membuat instance baru transaction manager
func NewTransactionManager(db *gorm.DB) *TransactionManager {
	return &TransactionManager{db: db}
}

// RunInTransaction menjalankan fungsi dalam sebuah transaction
func (t *TransactionManager) RunInTransaction(ctx context.Context, fn func(ctx context.Context) error) error {
	return WithTransaction(ctx, t.db, func(txCtx context.Context, _ *gorm.DB) error {
		return fn(txCtx)
	})
}

func WithTransaction(ctx context.Context, db *gorm.DB, fn func(ctx context.Context, tx *gorm.DB) error) error {
	tx := db.Begin()
	if tx.Error != nil {
		return tx.Error
	}

	// Set transaction to context
	txCtx := context.WithValue(ctx, helper.TxKey, tx)

	// Defer rollback in case of panic
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
			panic(r)
		}
	}()

	// Execute the function
	if err := fn(txCtx, tx); err != nil {
		tx.Rollback()
		return err
	}

	// Commit transaction
	return tx.Commit().Error
}
