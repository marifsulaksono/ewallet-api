package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"

	"github.com/google/uuid"
	"github.com/marifsulaksono/ewallet-api/internal/api/controller/v1/dto"
	"github.com/marifsulaksono/ewallet-api/internal/constants"
	"github.com/marifsulaksono/ewallet-api/internal/model"
	"github.com/marifsulaksono/ewallet-api/internal/pkg/helper"
	"github.com/marifsulaksono/ewallet-api/internal/pkg/utils/response"
	"github.com/marifsulaksono/ewallet-api/internal/repository/interfaces"
	"gorm.io/gorm"
)

type transactionService struct {
	walletRepo      interfaces.WalletRepository
	ledgerRepo      interfaces.LedgerRepository
	topupRepo       interfaces.TopupRepository
	paymentRepo     interfaces.PaymentRepository
	transferRepo    interfaces.TransferRepository
	idempotencyRepo interfaces.IdempotencyRepository
	txManager       interfaces.Transaction
}

func NewTransactionService(
	walletRepo interfaces.WalletRepository,
	ledgerRepo interfaces.LedgerRepository,
	topupRepo interfaces.TopupRepository,
	paymentRepo interfaces.PaymentRepository,
	transferRepo interfaces.TransferRepository,
	idempotencyRepo interfaces.IdempotencyRepository,
	txManager interfaces.Transaction,
) *transactionService {
	return &transactionService{
		walletRepo:      walletRepo,
		ledgerRepo:      ledgerRepo,
		topupRepo:       topupRepo,
		paymentRepo:     paymentRepo,
		transferRepo:    transferRepo,
		idempotencyRepo: idempotencyRepo,
		txManager:       txManager,
	}
}

func (s *transactionService) Topup(ctx context.Context, userID uuid.UUID, req dto.TopupRequest, idempotencyKey string) (*model.Topup, error) {
	// Validasi request
	if !helper.IsValidAmount(req.Amount) {
		return nil, response.ErrInvalidAmount
	}

	// Normalize amount
	normalizedAmount := helper.NormalizeMoney(req.Amount)

	// Idempotency: Lock-at-Start
	err := s.idempotencyCheck(ctx, idempotencyKey)
	if err != nil {
		return nil, err
	}

	var topup *model.Topup
	// Update wallet balance (atomic)
	if err := s.txManager.RunInTransaction(ctx, func(ctx context.Context) error {
		// Cek wallet ownership with lock
		wallet, err := s.walletRepo.GetByIDForUpdate(ctx, req.WalletID)
		if err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return response.ErrWalletNotFound
			}
			return err
		}

		if wallet.UserID != userID {
			return response.ErrUnauthorized
		}

		// Cek status wallet
		if wallet.Status != constants.WalletStatusActive {
			return response.ErrWalletSuspended
		}

		// IDs
		topupID := uuid.New()
		ledgerID := uuid.New()
		newBalance := wallet.Balance.Add(normalizedAmount)

		// Records
		topup = &model.Topup{
			ID:       topupID,
			WalletID: req.WalletID,
			Amount:   normalizedAmount,
			Status:   constants.TransactionStatusSuccess,
		}

		ledger := &model.LedgerEntry{
			ID:            ledgerID,
			WalletID:      req.WalletID,
			Type:          constants.LedgerTypeCredit,
			Amount:        normalizedAmount,
			BalanceAfter:  newBalance,
			ReferenceType: constants.ReferenceTypeTopup,
			ReferenceID:   &topupID,
			Description:   strPtr("Top-up transaction"),
		}

		if err := s.topupRepo.Create(ctx, topup); err != nil {
			return err
		}
		if err := s.ledgerRepo.Create(ctx, ledger); err != nil {
			return err
		}
		if err := s.walletRepo.UpdateBalance(ctx, req.WalletID, normalizedAmount); err != nil {
			return err
		}
		return nil
	}); err != nil {
		return nil, err
	}

	// Idempotency: Update-at-End
	if idempotencyKey != "" {
		respBody, _ := json.Marshal(topup)
		s.idempotencyRepo.Update(ctx, &model.IdempotencyKey{
			IdempotencyKey: idempotencyKey,
			ResponseCode:   200,
			ResponseBody:   strPtr(string(respBody)),
		})
	}

	return topup, nil
}

func (s *transactionService) Payment(ctx context.Context, userID uuid.UUID, req dto.PaymentRequest, idempotencyKey string) (*model.Payment, error) {
	// Validasi request
	if !helper.IsValidAmount(req.Amount) {
		return nil, response.ErrInvalidAmount
	}

	// Normalize amount
	normalizedAmount := helper.NormalizeMoney(req.Amount)

	// Idempotency: Lock-at-Start
	err := s.idempotencyCheck(ctx, idempotencyKey)
	if err != nil {
		return nil, err
	}

	var payment *model.Payment
	// Update wallet balance (atomic)
	if err := s.txManager.RunInTransaction(ctx, func(ctx context.Context) error {
		// Cek wallet ownership with lock
		wallet, err := s.walletRepo.GetByIDForUpdate(ctx, req.WalletID)
		if err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return response.ErrWalletNotFound
			}
			return err
		}

		if wallet.UserID != userID {
			return response.ErrUnauthorized
		}

		// Cek status wallet
		if wallet.Status != constants.WalletStatusActive {
			return response.ErrWalletSuspended
		}

		// Cek saldo
		if wallet.Balance.LessThan(normalizedAmount) {
			return response.ErrInsufficientBalance
		}

		// IDs
		paymentID := uuid.New()
		ledgerID := uuid.New()
		newBalance := wallet.Balance.Sub(normalizedAmount)

		// Records
		payment = &model.Payment{
			ID:       paymentID,
			WalletID: req.WalletID,
			Amount:   normalizedAmount,
			Status:   constants.TransactionStatusSuccess,
		}

		ledger := &model.LedgerEntry{
			ID:            ledgerID,
			WalletID:      req.WalletID,
			Type:          constants.LedgerTypeDebit,
			Amount:        normalizedAmount,
			BalanceAfter:  newBalance,
			ReferenceType: constants.ReferenceTypePayment,
			ReferenceID:   &paymentID,
			Description:   strPtr(fmt.Sprintf("Payment: %s", req.Reference)),
		}

		if err := s.paymentRepo.Create(ctx, payment); err != nil {
			return err
		}
		if err := s.ledgerRepo.Create(ctx, ledger); err != nil {
			return err
		}
		if err := s.walletRepo.UpdateBalance(ctx, req.WalletID, normalizedAmount.Neg()); err != nil {
			return err
		}
		return nil
	}); err != nil {
		return nil, err
	}

	// Idempotency: Update-at-End
	if idempotencyKey != "" {
		respBody, _ := json.Marshal(payment)
		s.idempotencyRepo.Update(ctx, &model.IdempotencyKey{
			IdempotencyKey: idempotencyKey,
			ResponseCode:   200,
			ResponseBody:   strPtr(string(respBody)),
		})
	}

	return payment, nil
}

func (s *transactionService) Transfer(ctx context.Context, userID uuid.UUID, req dto.TransferRequest, idempotencyKey string) (*model.Transfer, error) {
	// Validasi request
	if !helper.IsValidAmount(req.Amount) {
		return nil, response.ErrInvalidAmount
	}

	// Cek wallet tidak sama
	if req.FromWalletID == req.ToWalletID {
		return nil, response.NewCustomError(http.StatusBadRequest, "Tidak bisa mentransfer ke wallet yang sama", nil)
	}

	// Normalize amount
	normalizedAmount := helper.NormalizeMoney(req.Amount)

	// Idempotency: Lock-at-Start
	err := s.idempotencyCheck(ctx, idempotencyKey)
	if err != nil {
		return nil, err
	}

	var transfer *model.Transfer
	// Execute atomic transaction with deadlock prevention
	id1, id2 := req.FromWalletID, req.ToWalletID
	if id1.String() > id2.String() {
		id1, id2 = id2, id1
	}

	if err := s.txManager.RunInTransaction(ctx, func(ctx context.Context) error {
		// Lock wallets in fixed order
		w1, err := s.walletRepo.GetByIDForUpdate(ctx, id1)
		if err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return response.ErrWalletNotFound
			}
			return err
		}

		w2, err := s.walletRepo.GetByIDForUpdate(ctx, id2)
		if err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return response.ErrWalletNotFound
			}
			return err
		}

		// Re-fetch fromWallet and toWallet from the locked ones
		var fromWallet, toWallet *model.Wallet
		if id1 == req.FromWalletID {
			fromWallet, toWallet = w1, w2
		} else {
			fromWallet, toWallet = w2, w1
		}

		// Validation
		if fromWallet.UserID != userID {
			return response.ErrUnauthorized
		}
		if fromWallet.Status != constants.WalletStatusActive || toWallet.Status != constants.WalletStatusActive {
			return response.ErrWalletSuspended
		}
		if fromWallet.Balance.LessThan(normalizedAmount) {
			return response.ErrInsufficientBalance
		}
		if fromWallet.Currency != toWallet.Currency {
			return response.NewCustomError(http.StatusBadRequest, "Currency mismatch: transfer hanya didukung antar currency yang sama", nil)
		}

		// IDs
		transferID := uuid.New()
		debitLedgerID := uuid.New()
		creditLedgerID := uuid.New()
		fromNewBalance := fromWallet.Balance.Sub(normalizedAmount)
		toNewBalance := toWallet.Balance.Add(normalizedAmount)

		// Records
		transfer = &model.Transfer{
			ID:           transferID,
			FromWalletID: req.FromWalletID,
			ToWalletID:   req.ToWalletID,
			Amount:       normalizedAmount,
			Currency:     fromWallet.Currency,
			Status:       constants.TransactionStatusSuccess,
		}

		debitLedger := &model.LedgerEntry{
			ID:            debitLedgerID,
			WalletID:      req.FromWalletID,
			Type:          constants.LedgerTypeDebit,
			Amount:        normalizedAmount,
			BalanceAfter:  fromNewBalance,
			ReferenceType: constants.ReferenceTypeTransferOut,
			ReferenceID:   &transferID,
			Description:   strPtr(fmt.Sprintf("Transfer out to wallet %s", req.ToWalletID)),
		}

		creditLedger := &model.LedgerEntry{
			ID:            creditLedgerID,
			WalletID:      req.ToWalletID,
			Type:          constants.LedgerTypeCredit,
			Amount:        normalizedAmount,
			BalanceAfter:  toNewBalance,
			ReferenceType: constants.ReferenceTypeTransferIn,
			ReferenceID:   &transferID,
			Description:   strPtr(fmt.Sprintf("Transfer in from wallet %s", req.FromWalletID)),
		}

		if err := s.transferRepo.Create(ctx, transfer); err != nil {
			return err
		}
		if err := s.ledgerRepo.Create(ctx, debitLedger); err != nil {
			return err
		}
		if err := s.ledgerRepo.Create(ctx, creditLedger); err != nil {
			return err
		}
		if err := s.walletRepo.UpdateBalance(ctx, req.FromWalletID, normalizedAmount.Neg()); err != nil {
			return err
		}
		if err := s.walletRepo.UpdateBalance(ctx, req.ToWalletID, normalizedAmount); err != nil {
			return err
		}
		return nil
	}); err != nil {
		return nil, err
	}

	// Idempotency: Update-at-End
	if idempotencyKey != "" {
		respBody, _ := json.Marshal(transfer)
		s.idempotencyRepo.Update(ctx, &model.IdempotencyKey{
			IdempotencyKey: idempotencyKey,
			ResponseCode:   200,
			ResponseBody:   strPtr(string(respBody)),
		})
	}

	return transfer, nil
}

func (s *transactionService) ListTransactions(ctx context.Context, userID uuid.UUID, req dto.TransactionHistoryRequest) ([]model.LedgerEntry, int64, error) {
	// Validasi wallet ownership
	wallet, err := s.walletRepo.GetByID(ctx, req.WalletID)
	if err != nil {
		return nil, 0, err
	}

	if wallet.UserID != userID {
		return nil, 0, response.ErrUnauthorized
	}

	// Parse to filter struct
	filter := req.ParseToFilter()

	// Get ledger entries
	return s.ledgerRepo.FindAll(ctx, filter)
}

// GetTransactionDetail mengambil detail transaksi berdasarkan ledger ID
func (s *transactionService) GetTransactionDetail(ctx context.Context, userID uuid.UUID, ledgerID uuid.UUID) (interface{}, error) {
	ledger, err := s.ledgerRepo.GetByID(ctx, ledgerID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, response.ErrNotFound
		}
		return nil, err
	}

	// Validasi wallet ownership
	wallet, err := s.walletRepo.GetByID(ctx, ledger.WalletID)
	if err != nil {
		return nil, err
	}

	if wallet.UserID != userID {
		return nil, response.ErrUnauthorized
	}

	// Ambil detail berdasarkan reference type
	if ledger.ReferenceID == nil {
		return ledger, nil
	}

	switch ledger.ReferenceType {
	case constants.ReferenceTypeTopup:
		return s.topupRepo.GetByID(ctx, *ledger.ReferenceID)

	case constants.ReferenceTypePayment:
		return s.paymentRepo.GetByID(ctx, *ledger.ReferenceID)

	case constants.ReferenceTypeTransferOut, constants.ReferenceTypeTransferIn:
		return s.transferRepo.GetByID(ctx, *ledger.ReferenceID)

	default:
		return ledger, nil
	}
}

func strPtr(s string) *string {
	return &s
}

func (s *transactionService) idempotencyCheck(ctx context.Context, idempotencyKey string) error {
	if idempotencyKey != "" {
		err := s.idempotencyRepo.Create(ctx, &model.IdempotencyKey{
			IdempotencyKey: idempotencyKey,
		})
		if err != nil {
			existing, _ := s.idempotencyRepo.Get(ctx, idempotencyKey)
			if existing != nil {
				if existing.ResponseCode != 0 {
					return response.ErrDuplicateTransaction
				}
				return response.NewCustomError(http.StatusConflict, "Transaksi dengan idempotency key ini sedang diproses. Silakan coba lagi nanti.", nil)
			}
			return err
		}
	}
	return nil
}
