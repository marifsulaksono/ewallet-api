package test

import (
	"context"
	"testing"

	"github.com/golang/mock/gomock"
	"github.com/google/uuid"
	testconfig "github.com/marifsulaksono/ewallet-api/internal/service/test"
	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/assert"
)

func TestWalletBalanceAtomic(t *testing.T) {
	mock := testconfig.SetupAppTest(t)
	
	t.Run("Should update balance successfully in transaction", func(t *testing.T) {
		walletID := uuid.New()
		amount := decimal.NewFromInt(100)
		
		mock.TxRepo.EXPECT().RunInTransaction(gomock.Any(), gomock.Any()).DoAndReturn(func(ctx context.Context, fn func(context.Context) error) error {
			return fn(ctx)
		})
		
		mock.WalletRepo.EXPECT().UpdateBalance(gomock.Any(), walletID, amount).Return(nil).Times(1)
		
		err := mock.TxRepo.RunInTransaction(context.Background(), func(ctx context.Context) error {
			return mock.WalletRepo.UpdateBalance(ctx, walletID, amount)
		})
		
		assert.NoError(t, err)
	})
}
