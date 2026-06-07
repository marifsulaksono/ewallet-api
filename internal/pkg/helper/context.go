package helper

import (
	"context"

	"gorm.io/gorm"
)

type ctxTransactionKey struct{}

var TxKey = ctxTransactionKey{}

// GetDB adalah helper untuk mengambil gorm.DB dari context (jika ada transaksi)
// atau mengembalikan default DB jika tidak ada transaksi di context.
func GetDB(ctx context.Context, defaultDB *gorm.DB) *gorm.DB {
	if tx, ok := ctx.Value(TxKey).(*gorm.DB); ok {
		return tx
	}
	return defaultDB
}
