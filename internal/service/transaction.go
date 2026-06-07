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

	// Normalize & Validate Precision (Smallest Unit)
	normalizedAmount := helper.NormalizeMoney(req.Amount)
	if !normalizedAmount.Equal(req.Amount) {
		return nil, response.NewCustomError(http.StatusBadRequest, "Nominal tidak boleh memiliki lebih dari 2 digit desimal", nil)
	}

	// Idempotency: Replay Check
	idem, err := s.idempotencyCheck(ctx, idempotencyKey)
	if err != nil {
		return nil, err
	}
	if idem != nil && idem.ResponseCode != 0 {
		var result model.Topup
		if err := json.Unmarshal([]byte(*idem.ResponseBody), &result); err != nil {
			return nil, err
		}
		return &result, nil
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

		if wallet.Status != constants.WalletStatusActive {
			return response.ErrWalletSuspended
		}

		topupID := uuid.New()
		newBalance := wallet.Balance.Add(normalizedAmount)

		topup = &model.Topup{
			ID:       topupID,
			WalletID: req.WalletID,
			Amount:   normalizedAmount,
			Status:   constants.TransactionStatusSuccess,
		}

		ledger := &model.LedgerEntry{
			ID:            uuid.New(),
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

	// Idempotency: Save Response
	if idempotencyKey != "" {
		respBody, _ := json.Marshal(topup)
		s.idempotencyRepo.Update(ctx, &model.IdempotencyKey{
			IdempotencyKey: idempotencyKey,
			ResponseCode:   http.StatusOK,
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

	// Normalize & Validate Precision (Smallest Unit)
	normalizedAmount := helper.NormalizeMoney(req.Amount)
	if !normalizedAmount.Equal(req.Amount) {
		return nil, response.NewCustomError(http.StatusBadRequest, "Nominal tidak boleh memiliki lebih dari 2 digit desimal", nil)
	}

	// Idempotency: Replay Check
	idem, err := s.idempotencyCheck(ctx, idempotencyKey)
	if err != nil {
		return nil, err
	}
	if idem != nil && idem.ResponseCode != 0 {
		var result model.Payment
		if err := json.Unmarshal([]byte(*idem.ResponseBody), &result); err != nil {
			return nil, err
		}
		return &result, nil
	}

	var payment *model.Payment
	// Update wallet balance (atomic)
	if err := s.txManager.RunInTransaction(ctx, func(ctx context.Context) error {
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

		if wallet.Status != constants.WalletStatusActive {
			return response.ErrWalletSuspended
		}

		if wallet.Balance.LessThan(normalizedAmount) {
			return response.ErrInsufficientBalance
		}

		paymentID := uuid.New()
		newBalance := wallet.Balance.Sub(normalizedAmount)

		payment = &model.Payment{
			ID:       paymentID,
			WalletID: req.WalletID,
			Amount:   normalizedAmount,
			Status:   constants.TransactionStatusSuccess,
		}

		ledger := &model.LedgerEntry{
			ID:            uuid.New(),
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

	// Idempotency: Save Response
	if idempotencyKey != "" {
		respBody, _ := json.Marshal(payment)
		s.idempotencyRepo.Update(ctx, &model.IdempotencyKey{
			IdempotencyKey: idempotencyKey,
			ResponseCode:   http.StatusOK,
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

	if req.FromWalletID == req.ToWalletID {
		return nil, response.NewCustomError(http.StatusBadRequest, "Tidak bisa mentransfer ke wallet yang sama", nil)
	}

	// Normalize & Validate Precision (Smallest Unit)
	normalizedAmount := helper.NormalizeMoney(req.Amount)
	if !normalizedAmount.Equal(req.Amount) {
		return nil, response.NewCustomError(http.StatusBadRequest, "Nominal tidak boleh memiliki lebih dari 2 digit desimal", nil)
	}

	// Idempotency: Replay Check
	idem, err := s.idempotencyCheck(ctx, idempotencyKey)
	if err != nil {
		return nil, err
	}
	if idem != nil && idem.ResponseCode != 0 {
		var result model.Transfer
		if err := json.Unmarshal([]byte(*idem.ResponseBody), &result); err != nil {
			return nil, err
		}
		return &result, nil
	}

	var transfer *model.Transfer
	id1, id2 := req.FromWalletID, req.ToWalletID
	if id1.String() > id2.String() {
		id1, id2 = id2, id1
	}

	if err := s.txManager.RunInTransaction(ctx, func(ctx context.Context) error {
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

		var fromWallet, toWallet *model.Wallet
		if id1 == req.FromWalletID {
			fromWallet, toWallet = w1, w2
		} else {
			fromWallet, toWallet = w2, w1
		}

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

		transferID := uuid.New()
		transfer = &model.Transfer{
			ID:           transferID,
			FromWalletID: req.FromWalletID,
			ToWalletID:   req.ToWalletID,
			Amount:       normalizedAmount,
			Currency:     fromWallet.Currency,
			Status:       constants.TransactionStatusSuccess,
		}

		if err := s.transferRepo.Create(ctx, transfer); err != nil {
			return err
		}
		
		// Ledgers
		if err := s.ledgerRepo.Create(ctx, &model.LedgerEntry{
			ID: uuid.New(), WalletID: req.FromWalletID, Type: constants.LedgerTypeDebit,
			Amount: normalizedAmount, BalanceAfter: fromWallet.Balance.Sub(normalizedAmount),
			ReferenceType: constants.ReferenceTypeTransferOut, ReferenceID: &transferID,
			Description: strPtr(fmt.Sprintf("Transfer out to %s", req.ToWalletID)),
		}); err != nil {
			return err
		}
		if err := s.ledgerRepo.Create(ctx, &model.LedgerEntry{
			ID: uuid.New(), WalletID: req.ToWalletID, Type: constants.LedgerTypeCredit,
			Amount: normalizedAmount, BalanceAfter: toWallet.Balance.Add(normalizedAmount),
			ReferenceType: constants.ReferenceTypeTransferIn, ReferenceID: &transferID,
			Description: strPtr(fmt.Sprintf("Transfer in from %s", req.FromWalletID)),
		}); err != nil {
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

	// Idempotency: Save Response
	if idempotencyKey != "" {
		respBody, _ := json.Marshal(transfer)
		s.idempotencyRepo.Update(ctx, &model.IdempotencyKey{
			IdempotencyKey: idempotencyKey,
			ResponseCode:   http.StatusOK,
			ResponseBody:   strPtr(string(respBody)),
		})
	}

	return transfer, nil
}

func (s *transactionService) ListTransactions(ctx context.Context, userID uuid.UUID, req dto.TransactionHistoryRequest) ([]model.LedgerEntry, int64, error) {
	wallet, err := s.walletRepo.GetByID(ctx, req.WalletID)
	if err != nil {
		return nil, 0, err
	}
	if wallet.UserID != userID {
		return nil, 0, response.ErrUnauthorized
	}
	return s.ledgerRepo.FindAll(ctx, req.ParseToFilter())
}

func (s *transactionService) GetTransactionDetail(ctx context.Context, userID uuid.UUID, ledgerID uuid.UUID) (interface{}, error) {
	ledger, err := s.ledgerRepo.GetByID(ctx, ledgerID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, response.ErrNotFound
		}
		return nil, err
	}

	wallet, err := s.walletRepo.GetByID(ctx, ledger.WalletID)
	if err != nil {
		return nil, err
	}
	if wallet.UserID != userID {
		return nil, response.ErrUnauthorized
	}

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

func (s *transactionService) idempotencyCheck(ctx context.Context, idempotencyKey string) (*model.IdempotencyKey, error) {
	if idempotencyKey == "" {
		return nil, nil
	}

	err := s.idempotencyRepo.Create(ctx, &model.IdempotencyKey{
		IdempotencyKey: idempotencyKey,
	})
	if err != nil {
		existing, errGet := s.idempotencyRepo.Get(ctx, idempotencyKey)
		if errGet != nil {
			return nil, errGet
		}
		if existing.ResponseCode == 0 {
			return nil, response.NewCustomError(http.StatusConflict, "Transaksi sedang diproses", nil)
		}
		return existing, nil
	}
	return nil, nil
}
