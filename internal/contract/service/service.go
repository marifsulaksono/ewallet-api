package service

import (
	"context"

	"github.com/marifsulaksono/ewallet-api/internal/contract/repository"
	"github.com/marifsulaksono/ewallet-api/internal/service"
	"github.com/marifsulaksono/ewallet-api/internal/service/interfaces"
)

type ServiceContract interface {
	GetUser() interfaces.UserService
	GetAuth() interfaces.AuthService
	GetRole() interfaces.RoleService
	GetWallet() interfaces.WalletService
	GetTransaction() interfaces.TransactionService
}

type Contract struct {
	User        interfaces.UserService
	Auth        interfaces.AuthService
	Role        interfaces.RoleService
	Wallet      interfaces.WalletService
	Transaction interfaces.TransactionService
}

// NewService is used to prepare service dependency injection
func NewService(ctx context.Context, r repository.RepositoryContract) (ServiceContract, error) {
	user := service.NewUserService(r)
	auth := service.NewAuthService(r)
	role := service.NewRoleService(r)
	wallet := service.NewWalletService(r.GetWallet())
	transaction := service.NewTransactionService(
		r.GetWallet(),
		r.GetLedger(),
		r.GetTopup(),
		r.GetPayment(),
		r.GetTransfer(),
		r.GetIdempotency(),
		r.GetTransaction(),
	)

	return &Contract{
		User:        user,
		Auth:        auth,
		Role:        role,
		Wallet:      wallet,
		Transaction: transaction,
	}, nil
}

func (s *Contract) GetUser() interfaces.UserService {
	return s.User
}

func (s *Contract) GetAuth() interfaces.AuthService {
	return s.Auth
}

func (s *Contract) GetRole() interfaces.RoleService {
	return s.Role
}

func (s *Contract) GetWallet() interfaces.WalletService {
	return s.Wallet
}

func (s *Contract) GetTransaction() interfaces.TransactionService {
	return s.Transaction
}
