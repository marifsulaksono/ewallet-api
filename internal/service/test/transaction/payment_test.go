package test

import (
	"context"
	"testing"

	"github.com/golang/mock/gomock"
	"github.com/google/uuid"
	"github.com/marifsulaksono/ewallet-api/internal/api/controller/v1/dto"
	"github.com/marifsulaksono/ewallet-api/internal/constants"
	"github.com/marifsulaksono/ewallet-api/internal/model"
	"github.com/marifsulaksono/ewallet-api/internal/service"
	testconfig "github.com/marifsulaksono/ewallet-api/internal/service/test"
	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/assert"
)

func TestPaymentService(t *testing.T) {
	userID := uuid.New()
	walletID := uuid.New()

	t.Run("Happy Path - Successful Payment", func(t *testing.T) {
		mock := testconfig.SetupAppTest(t)
		defer mock.Ctrl.Finish()
		svc := service.NewTransactionService(
			mock.WalletRepo,
			mock.LedgerRepo,
			mock.TopupRepo,
			mock.PaymentRepo,
			mock.TransferRepo,
			mock.IdempotencyRepo,
			mock.TxRepo,
		)
		req := dto.PaymentRequest{
			WalletID:  walletID,
			Amount:    decimal.NewFromInt(50),
			Reference: "ref123",
		}
		
		mock.TxRepo.EXPECT().RunInTransaction(gomock.Any(), gomock.Any()).DoAndReturn(func(ctx context.Context, fn func(context.Context) error) error {
			return fn(ctx)
		})
		
		mock.WalletRepo.EXPECT().GetByIDForUpdate(gomock.Any(), walletID).Return(&model.Wallet{UserID: userID, Status: constants.WalletStatusActive, Balance: decimal.NewFromInt(100), Currency: "IDR"}, nil)
		
		mock.PaymentRepo.EXPECT().Create(gomock.Any(), gomock.Any()).Return(nil)
		mock.LedgerRepo.EXPECT().Create(gomock.Any(), gomock.Any()).Return(nil)
		mock.WalletRepo.EXPECT().UpdateBalance(gomock.Any(), walletID, gomock.Any()).Return(nil)
		
		_, err := svc.Payment(context.Background(), userID, req, "")
		assert.NoError(t, err)
	})

	t.Run("Negative Path - Insufficient Balance", func(t *testing.T) {
		mock := testconfig.SetupAppTest(t)
		defer mock.Ctrl.Finish()
		svc := service.NewTransactionService(
			mock.WalletRepo,
			mock.LedgerRepo,
			mock.TopupRepo,
			mock.PaymentRepo,
			mock.TransferRepo,
			mock.IdempotencyRepo,
			mock.TxRepo,
		)
		req := dto.PaymentRequest{
			WalletID:  walletID,
			Amount:    decimal.NewFromInt(150),
			Reference: "ref123",
		}

		mock.TxRepo.EXPECT().RunInTransaction(gomock.Any(), gomock.Any()).DoAndReturn(func(ctx context.Context, fn func(context.Context) error) error {
			return fn(ctx)
		})
		
		mock.WalletRepo.EXPECT().GetByIDForUpdate(gomock.Any(), walletID).Return(&model.Wallet{UserID: userID, Status: constants.WalletStatusActive, Balance: decimal.NewFromInt(100), Currency: "IDR"}, nil)

		_, err := svc.Payment(context.Background(), userID, req, "")
		assert.Error(t, err)
	})
}
