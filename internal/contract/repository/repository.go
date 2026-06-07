package repository

import (
	"context"

	"github.com/marifsulaksono/ewallet-api/internal/contract/common"
	"github.com/marifsulaksono/ewallet-api/internal/repository"
	"github.com/marifsulaksono/ewallet-api/internal/repository/interfaces"
)

type RepositoryContract interface {
	GetUser() interfaces.UserRepository
	GetAuth() interfaces.AuthRepository
	GetRole() interfaces.RoleRepository
	GetWallet() interfaces.WalletRepository
	GetLedger() interfaces.LedgerRepository
	GetTopup() interfaces.TopupRepository
	GetPayment() interfaces.PaymentRepository
	GetTransfer() interfaces.TransferRepository
	GetIdempotency() interfaces.IdempotencyRepository
	GetTransaction() interfaces.Transaction
}

type Contract struct {
	User        interfaces.UserRepository
	Auth        interfaces.AuthRepository
	Role        interfaces.RoleRepository
	Wallet      interfaces.WalletRepository
	Ledger      interfaces.LedgerRepository
	Topup       interfaces.TopupRepository
	Payment     interfaces.PaymentRepository
	Transfer    interfaces.TransferRepository
	Idempotency interfaces.IdempotencyRepository
	Transaction interfaces.Transaction
}

// NewRepository is used to prepare repository dependency injection
func NewRepository(ctx context.Context, common *common.Contract) (RepositoryContract, error) {
	role := repository.NewRoleRepository(common.DB)
	user := repository.NewUserRepository(common.DB, common.Redis)
	auth := repository.NewAuthRepository(common.DB)
	wallet := repository.NewWalletRepository(common.DB)
	ledger := repository.NewLedgerRepository(common.DB)
	topup := repository.NewTopupRepository(common.DB)
	payment := repository.NewPaymentRepository(common.DB)
	transfer := repository.NewTransferRepository(common.DB)
	idempotency := repository.NewIdempotencyRepository(common.DB)
	transaction := repository.NewTransactionManager(common.DB)

	return &Contract{
		User:        user,
		Auth:        auth,
		Role:        role,
		Wallet:      wallet,
		Ledger:      ledger,
		Topup:       topup,
		Payment:     payment,
		Transfer:    transfer,
		Idempotency: idempotency,
		Transaction: transaction,
	}, nil
}

func (r *Contract) GetUser() interfaces.UserRepository {
	return r.User
}

func (r *Contract) GetAuth() interfaces.AuthRepository {
	return r.Auth
}

func (r *Contract) GetRole() interfaces.RoleRepository {
	return r.Role
}

func (r *Contract) GetWallet() interfaces.WalletRepository {
	return r.Wallet
}

func (r *Contract) GetLedger() interfaces.LedgerRepository {
	return r.Ledger
}

func (r *Contract) GetTopup() interfaces.TopupRepository {
	return r.Topup
}

func (r *Contract) GetPayment() interfaces.PaymentRepository {
	return r.Payment
}

func (r *Contract) GetTransfer() interfaces.TransferRepository {
	return r.Transfer
}

func (r *Contract) GetIdempotency() interfaces.IdempotencyRepository {
	return r.Idempotency
}

func (r *Contract) GetTransaction() interfaces.Transaction {
	return r.Transaction
}
