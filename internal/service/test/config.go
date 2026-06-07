package test

import (
	"testing"

	"github.com/golang/mock/gomock"
	mock_repo_contract "github.com/marifsulaksono/ewallet-api/shared/mock/contract/repository"
	mock_repository "github.com/marifsulaksono/ewallet-api/shared/mock/repository"
)

type SetupApp struct {
	Ctrl *gomock.Controller

	ContractRepo *mock_repo_contract.MockRepositoryContract

	UserRepo        *mock_repository.MockUserRepository
	WalletRepo      *mock_repository.MockWalletRepository
	LedgerRepo      *mock_repository.MockLedgerRepository
	TopupRepo       *mock_repository.MockTopupRepository
	PaymentRepo     *mock_repository.MockPaymentRepository
	TransferRepo    *mock_repository.MockTransferRepository
	IdempotencyRepo *mock_repository.MockIdempotencyRepository
	TxRepo          *mock_repository.MockTransaction
}

func SetupAppTest(t *testing.T) *SetupApp {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	userRepo := mock_repository.NewMockUserRepository(ctrl)
	walletRepo := mock_repository.NewMockWalletRepository(ctrl)
	ledgerRepo := mock_repository.NewMockLedgerRepository(ctrl)
	topupRepo := mock_repository.NewMockTopupRepository(ctrl)
	paymentRepo := mock_repository.NewMockPaymentRepository(ctrl)
	transferRepo := mock_repository.NewMockTransferRepository(ctrl)
	idempotencyRepo := mock_repository.NewMockIdempotencyRepository(ctrl)
	txRepo := mock_repository.NewMockTransaction(ctrl)

	contractRepo := mock_repo_contract.NewMockRepositoryContract(ctrl)

	contractRepo.EXPECT().GetUser().Return(userRepo).AnyTimes()
	contractRepo.EXPECT().GetWallet().Return(walletRepo).AnyTimes()
	contractRepo.EXPECT().GetLedger().Return(ledgerRepo).AnyTimes()
	contractRepo.EXPECT().GetTopup().Return(topupRepo).AnyTimes()
	contractRepo.EXPECT().GetPayment().Return(paymentRepo).AnyTimes()
	contractRepo.EXPECT().GetTransfer().Return(transferRepo).AnyTimes()
	contractRepo.EXPECT().GetIdempotency().Return(idempotencyRepo).AnyTimes()
	contractRepo.EXPECT().GetTransaction().Return(txRepo).AnyTimes()

	return &SetupApp{
		Ctrl:            ctrl,
		ContractRepo:    contractRepo,
		UserRepo:        userRepo,
		WalletRepo:      walletRepo,
		LedgerRepo:      ledgerRepo,
		TopupRepo:       topupRepo,
		PaymentRepo:     paymentRepo,
		TransferRepo:    transferRepo,
		IdempotencyRepo: idempotencyRepo,
		TxRepo:          txRepo,
	}
}
