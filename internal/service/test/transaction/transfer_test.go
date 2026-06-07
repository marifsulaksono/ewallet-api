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

func TestTransferService(t *testing.T) {
	userID := uuid.New()
	fromWalletID := uuid.New()
	toWalletID := uuid.New()

	t.Run("Happy Path - Successful Transfer", func(t *testing.T) {
		mock := testconfig.SetupAppTest(t)
		svc := service.NewTransactionService(
			mock.WalletRepo,
			mock.LedgerRepo,
			mock.TopupRepo,
			mock.PaymentRepo,
			mock.TransferRepo,
			mock.IdempotencyRepo,
			mock.TxRepo,
		)
		req := dto.TransferRequest{
			FromWalletID: fromWalletID,
			ToWalletID:   toWalletID,
			Amount:       decimal.NewFromInt(100),
		}
		
		mock.TxRepo.EXPECT().RunInTransaction(gomock.Any(), gomock.Any()).DoAndReturn(func(ctx context.Context, fn func(context.Context) error) error {
			return fn(ctx)
		})
		
		// Setup mock objects and expectations for successful transfer
		w1 := &model.Wallet{UserID: userID, Status: constants.WalletStatusActive, Balance: decimal.NewFromInt(200), Currency: "IDR"}
		w2 := &model.Wallet{UserID: userID, Status: constants.WalletStatusActive, Balance: decimal.NewFromInt(100), Currency: "IDR"}
		
		id1, id2 := fromWalletID, toWalletID
		if id1.String() > id2.String() {
			id1, id2 = id2, id1
		}
		
		mock.WalletRepo.EXPECT().GetByIDForUpdate(gomock.Any(), id1).Return(w1, nil)
		mock.WalletRepo.EXPECT().GetByIDForUpdate(gomock.Any(), id2).Return(w2, nil)
		
		mock.TransferRepo.EXPECT().Create(gomock.Any(), gomock.Any()).Return(nil)
		mock.LedgerRepo.EXPECT().Create(gomock.Any(), gomock.Any()).Return(nil).Times(2)
		mock.WalletRepo.EXPECT().UpdateBalance(gomock.Any(), fromWalletID, gomock.Any()).Return(nil)
		mock.WalletRepo.EXPECT().UpdateBalance(gomock.Any(), toWalletID, gomock.Any()).Return(nil)
		
		_, err := svc.Transfer(context.Background(), userID, req, "")
		assert.NoError(t, err)
	})

	t.Run("Negative Path - Insufficient Balance", func(t *testing.T) {
		mock := testconfig.SetupAppTest(t)
		svc := service.NewTransactionService(
			mock.WalletRepo,
			mock.LedgerRepo,
			mock.TopupRepo,
			mock.PaymentRepo,
			mock.TransferRepo,
			mock.IdempotencyRepo,
			mock.TxRepo,
		)
		req := dto.TransferRequest{
			FromWalletID: fromWalletID,
			ToWalletID:   toWalletID,
			Amount:       decimal.NewFromInt(500),
		}
		
		mock.TxRepo.EXPECT().RunInTransaction(gomock.Any(), gomock.Any()).DoAndReturn(func(ctx context.Context, fn func(context.Context) error) error {
			return fn(ctx)
		})
		
		mock.WalletRepo.EXPECT().GetByIDForUpdate(gomock.Any(), gomock.Any()).Return(&model.Wallet{UserID: userID, Status: constants.WalletStatusActive, Balance: decimal.NewFromInt(100), Currency: "IDR"}, nil).AnyTimes()

		_, err := svc.Transfer(context.Background(), userID, req, "")
		assert.Error(t, err)
	})

	t.Run("Negative Path - Currency Mismatch", func(t *testing.T) {
		mock := testconfig.SetupAppTest(t)
		svc := service.NewTransactionService(
			mock.WalletRepo,
			mock.LedgerRepo,
			mock.TopupRepo,
			mock.PaymentRepo,
			mock.TransferRepo,
			mock.IdempotencyRepo,
			mock.TxRepo,
		)
		req := dto.TransferRequest{
			FromWalletID: fromWalletID,
			ToWalletID:   toWalletID,
			Amount:       decimal.NewFromInt(10),
		}

		// It DOES call RunInTransaction in the current implementation, so we must mock it or expect it
		mock.TxRepo.EXPECT().RunInTransaction(gomock.Any(), gomock.Any()).DoAndReturn(func(ctx context.Context, fn func(context.Context) error) error {
			return fn(ctx)
		})
		
		mock.WalletRepo.EXPECT().GetByIDForUpdate(gomock.Any(), fromWalletID).Return(&model.Wallet{UserID: userID, Status: constants.WalletStatusActive, Balance: decimal.NewFromInt(100), Currency: "IDR"}, nil)
		mock.WalletRepo.EXPECT().GetByIDForUpdate(gomock.Any(), toWalletID).Return(&model.Wallet{UserID: uuid.New(), Status: constants.WalletStatusActive, Balance: decimal.NewFromInt(100), Currency: "USD"}, nil)

		_, err := svc.Transfer(context.Background(), userID, req, "")
		assert.Error(t, err)
	})

	t.Run("Edge Case - Same Wallet Transfer", func(t *testing.T) {
		mock := testconfig.SetupAppTest(t)
		svc := service.NewTransactionService(
			mock.WalletRepo,
			mock.LedgerRepo,
			mock.TopupRepo,
			mock.PaymentRepo,
			mock.TransferRepo,
			mock.IdempotencyRepo,
			mock.TxRepo,
		)
		req := dto.TransferRequest{
			FromWalletID: fromWalletID,
			ToWalletID:   fromWalletID,
			Amount:       decimal.NewFromInt(10),
		}

		_, err := svc.Transfer(context.Background(), userID, req, "")
		assert.Error(t, err)
	})

	t.Run("Negative Path - Unauthorized Access", func(t *testing.T) {
		mock := testconfig.SetupAppTest(t)
		svc := service.NewTransactionService(
			mock.WalletRepo,
			mock.LedgerRepo,
			mock.TopupRepo,
			mock.PaymentRepo,
			mock.TransferRepo,
			mock.IdempotencyRepo,
			mock.TxRepo,
		)
		req := dto.TransferRequest{
			FromWalletID: fromWalletID,
			ToWalletID:   toWalletID,
			Amount:       decimal.NewFromInt(10),
		}

		mock.TxRepo.EXPECT().RunInTransaction(gomock.Any(), gomock.Any()).DoAndReturn(func(ctx context.Context, fn func(context.Context) error) error {
			return fn(ctx)
		})
		
		// Use AnyTimes to allow for repeated calls in the same transaction block if necessary, 
		// but make sure it returns the unauthorized wallet.
		mock.WalletRepo.EXPECT().GetByIDForUpdate(gomock.Any(), gomock.Any()).Return(&model.Wallet{UserID: uuid.New(), Status: constants.WalletStatusActive, Balance: decimal.NewFromInt(100), Currency: "IDR"}, nil).AnyTimes()

		_, err := svc.Transfer(context.Background(), userID, req, "")
		assert.Error(t, err)
	})
}
