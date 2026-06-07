package service

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/marifsulaksono/ewallet-api/internal/api/controller/v1/dto"
	"github.com/marifsulaksono/ewallet-api/internal/constants"
	"github.com/marifsulaksono/ewallet-api/internal/model"
	"github.com/marifsulaksono/ewallet-api/internal/pkg/helper"
	"github.com/marifsulaksono/ewallet-api/internal/pkg/utils/response"
	"github.com/marifsulaksono/ewallet-api/internal/repository/interfaces"
	"gorm.io/gorm"
)

type walletService struct {
	repo interfaces.WalletRepository
}

func NewWalletService(repo interfaces.WalletRepository) *walletService {
	return &walletService{repo: repo}
}

func (s *walletService) CreateWallet(ctx context.Context, userID uuid.UUID, req dto.CreateWalletRequest) (*model.Wallet, error) {
	// Cek apakah user sudah memiliki wallet dengan currency yang sama
	existingWallet, err := s.repo.GetByUserIDAndCurrency(ctx, userID, req.Currency)
	if err == nil && existingWallet != nil {
		return nil, response.ErrConflict
	}
	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, err
	}

	// Buat wallet baru
	wallet := &model.Wallet{
		ID:       uuid.New(),
		UserID:   userID,
		Currency: req.Currency,
		Balance:  helper.ZeroAmount(),
		Status:   constants.WalletStatusActive,
	}

	if err := s.repo.Create(ctx, wallet); err != nil {
		return nil, err
	}

	return wallet, nil
}

func (s *walletService) ListWallets(ctx context.Context, userID uuid.UUID, req dto.WalletListRequest) ([]model.Wallet, int64, error) {
	return s.repo.GetAllByUserID(ctx, userID, req.Page, req.Limit)
}

func (s *walletService) GetWalletDetail(ctx context.Context, userID uuid.UUID, walletID uuid.UUID) (*model.Wallet, error) {
	wallet, err := s.repo.GetByID(ctx, walletID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, response.ErrWalletNotFound
		}
		return nil, err
	}

	// Pastikan wallet milik user yang request
	if wallet.UserID != userID {
		return nil, response.ErrForbidden
	}

	return wallet, nil
}

func (s *walletService) UpdateWallet(ctx context.Context, userID uuid.UUID, walletID uuid.UUID, req dto.UpdateWalletRequest) (*model.Wallet, error) {
	wallet, err := s.repo.GetByID(ctx, walletID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, response.ErrWalletNotFound
		}
		return nil, err
	}

	// Pastikan wallet milik user yang request
	if wallet.UserID != userID {
		return nil, response.ErrForbidden
	}

	wallet.Status = req.Status
	if err := s.repo.Update(ctx, wallet); err != nil {
		return nil, err
	}

	return wallet, nil
}

func (s *walletService) SuspendWallet(ctx context.Context, userID uuid.UUID, walletID uuid.UUID) (*model.Wallet, error) {
	wallet, err := s.repo.GetByID(ctx, walletID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, response.ErrWalletNotFound
		}
		return nil, err
	}

	// Pastikan wallet milik user yang request
	if wallet.UserID != userID {
		return nil, response.ErrForbidden
	}

	wallet.Status = constants.WalletStatusSuspended
	if err := s.repo.Update(ctx, wallet); err != nil {
		return nil, err
	}

	return wallet, nil
}

func (s *walletService) DeleteWallet(ctx context.Context, userID uuid.UUID, walletID uuid.UUID) error {
	wallet, err := s.repo.GetByID(ctx, walletID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return response.ErrWalletNotFound
		}
		return err
	}

	// Pastikan wallet milik user yang request
	if wallet.UserID != userID {
		return response.ErrForbidden
	}

	// Cek saldo, wallet dengan saldo > 0 tidak boleh dihapus
	if !wallet.Balance.IsZero() {
		return response.ErrWalletNotEmpty
	}

	return s.repo.Delete(ctx, walletID)
}
