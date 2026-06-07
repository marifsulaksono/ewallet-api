package v1

import (
	"net/http"

	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
	"github.com/marifsulaksono/ewallet-api/internal/api/controller/v1/dto"
	"github.com/marifsulaksono/ewallet-api/internal/contract/service"
	"github.com/marifsulaksono/ewallet-api/internal/model"
	"github.com/marifsulaksono/ewallet-api/internal/pkg/helper"
	"github.com/marifsulaksono/ewallet-api/internal/pkg/utils/response"
	"github.com/marifsulaksono/ewallet-api/internal/service/interfaces"
)

// TransactionController handles transaction endpoints
type TransactionController struct {
	Service interfaces.TransactionService
}

// NewTransactionController creates a new transaction controller
func NewTransactionController(svc service.ServiceContract) *TransactionController {
	return &TransactionController{Service: svc.GetTransaction()}
}

// Topup performs a topup transaction
func (h *TransactionController) Topup(c echo.Context) error {
	var (
		ctx     = c.Request().Context()
		request dto.TopupRequest
		userID  = c.Get("user_id").(string)
	)

	userUUID, err := uuid.Parse(userID)
	if err != nil {
		return response.BuildErrorResponse(c, response.ErrUnauthorized)
	}

	walletID, err := uuid.Parse(c.Param("id"))
	if err == nil {
		request.WalletID = walletID
	}

	if err := helper.BindRequest(c, &request, false); err != nil {
		return response.BuildErrorResponse(c, err)
	}

	idempotencyKey := c.Request().Header.Get("X-Idempotency-Key")

	data, err := h.Service.Topup(ctx, userUUID, request, idempotencyKey)
	if err != nil {
		return response.BuildErrorResponse(c, err)
	}

	return response.BuildSuccessResponse(c, http.StatusOK, "Topup berhasil", dto.MapToTopupResponse(data), nil)
}

// Payment performs a payment transaction
func (h *TransactionController) Payment(c echo.Context) error {
	var (
		ctx     = c.Request().Context()
		request dto.PaymentRequest
		userID  = c.Get("user_id").(string)
	)

	userUUID, err := uuid.Parse(userID)
	if err != nil {
		return response.BuildErrorResponse(c, response.ErrUnauthorized)
	}

	walletID, err := uuid.Parse(c.Param("id"))
	if err == nil {
		request.WalletID = walletID
	}

	if err := helper.BindRequest(c, &request, false); err != nil {
		return response.BuildErrorResponse(c, err)
	}

	idempotencyKey := c.Request().Header.Get("X-Idempotency-Key")

	data, err := h.Service.Payment(ctx, userUUID, request, idempotencyKey)
	if err != nil {
		return response.BuildErrorResponse(c, err)
	}

	return response.BuildSuccessResponse(c, http.StatusOK, "Payment berhasil", dto.MapToPaymentResponse(data, request.Reference), nil)
}

// Transfer performs a transfer transaction
func (h *TransactionController) Transfer(c echo.Context) error {
	var (
		ctx     = c.Request().Context()
		request dto.TransferRequest
		userID  = c.Get("user_id").(string)
	)

	userUUID, err := uuid.Parse(userID)
	if err != nil {
		return response.BuildErrorResponse(c, response.ErrUnauthorized)
	}

	if err := helper.BindRequest(c, &request, false); err != nil {
		return response.BuildErrorResponse(c, err)
	}

	idempotencyKey := c.Request().Header.Get("X-Idempotency-Key")

	data, err := h.Service.Transfer(ctx, userUUID, request, idempotencyKey)
	if err != nil {
		return response.BuildErrorResponse(c, err)
	}

	return response.BuildSuccessResponse(c, http.StatusOK, "Transfer berhasil", dto.MapToTransferResponse(data), nil)
}

// ListTransactions lists transaction history
func (h *TransactionController) ListTransactions(c echo.Context) error {
	var (
		ctx     = c.Request().Context()
		request dto.TransactionHistoryRequest
		userID  = c.Get("user_id").(string)
	)

	userUUID, err := uuid.Parse(userID)
	if err != nil {
		return response.BuildErrorResponse(c, response.ErrUnauthorized)
	}

	walletID, err := uuid.Parse(c.Param("id"))
	if err == nil {
		request.WalletID = walletID
	}

	if err := helper.BindRequest(c, &request, false); err != nil {
		return response.BuildErrorResponse(c, err)
	}

	if request.Limit == 0 {
		request.Limit = 10
	}
	if request.Page == 0 {
		request.Page = 1
	}

	data, total, err := h.Service.ListTransactions(ctx, userUUID, request)
	if err != nil {
		return response.BuildErrorResponse(c, err)
	}

	responses := make([]dto.LedgerResponse, len(data))
	for i, ledger := range data {
		responses[i] = *dto.MapToLedgerResponse(&ledger)
	}

	meta := helper.NewMetadata(request.Page, request.Limit, len(data), int(total))
	return response.BuildSuccessResponse(c, http.StatusOK, "Histori transaksi berhasil diambil", responses, meta)
}

// GetTransactionDetail gets detail of a specific transaction
func (h *TransactionController) GetTransactionDetail(c echo.Context) error {
	var (
		ctx    = c.Request().Context()
		userID = c.Get("user_id").(string)
	)

	userUUID, err := uuid.Parse(userID)
	if err != nil {
		return response.BuildErrorResponse(c, response.ErrUnauthorized)
	}

	ledgerID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		return response.BuildErrorResponse(c, response.ErrNotFound)
	}

	data, err := h.Service.GetTransactionDetail(ctx, userUUID, ledgerID)
	if err != nil {
		return response.BuildErrorResponse(c, err)
	}

	// Dynamic mapping based on model type
	var mappedData interface{}
	switch m := data.(type) {
	case *model.LedgerEntry:
		mappedData = dto.MapToLedgerResponse(m)
	case *model.Topup:
		mappedData = dto.MapToTopupResponse(m)
	case *model.Payment:
		mappedData = dto.MapToPaymentResponse(m, "") // Reference might be unknown here
	case *model.Transfer:
		mappedData = dto.MapToTransferResponse(m)
	default:
		mappedData = data
	}

	return response.BuildSuccessResponse(c, http.StatusOK, "Detail transaksi berhasil diambil", mappedData, nil)
}
