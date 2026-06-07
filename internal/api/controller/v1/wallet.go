package v1

import (
	"net/http"

	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
	"github.com/marifsulaksono/ewallet-api/internal/api/controller/v1/dto"
	"github.com/marifsulaksono/ewallet-api/internal/contract/service"
	"github.com/marifsulaksono/ewallet-api/internal/pkg/helper"
	"github.com/marifsulaksono/ewallet-api/internal/pkg/utils/response"
	"github.com/marifsulaksono/ewallet-api/internal/service/interfaces"
)

// WalletController handles wallet endpoints
type WalletController struct {
	Service interfaces.WalletService
}

// NewWalletController creates a new wallet controller
func NewWalletController(svc service.ServiceContract) *WalletController {
	return &WalletController{Service: svc.GetWallet()}
}

// CreateWallet creates a new wallet
func (h *WalletController) CreateWallet(c echo.Context) error {
	var (
		ctx     = c.Request().Context()
		request dto.CreateWalletRequest
		userID  = c.Get("user_id").(string)
	)

	userUUID, err := uuid.Parse(userID)
	if err != nil {
		return response.BuildErrorResponse(c, response.ErrUnauthorized)
	}

	if err := helper.BindRequest(c, &request, false); err != nil {
		return response.BuildErrorResponse(c, err)
	}

	data, err := h.Service.CreateWallet(ctx, userUUID, request)
	if err != nil {
		return response.BuildErrorResponse(c, err)
	}

	return response.BuildSuccessResponse(c, http.StatusCreated, "Wallet berhasil dibuat", dto.MapToWalletResponse(data), nil)
}

// ListWallets lists all wallets for the authenticated user
func (h *WalletController) ListWallets(c echo.Context) error {
	var (
		ctx     = c.Request().Context()
		request dto.WalletListRequest
		userID  = c.Get("user_id").(string)
	)

	userUUID, err := uuid.Parse(userID)
	if err != nil {
		return response.BuildErrorResponse(c, response.ErrUnauthorized)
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

	data, total, err := h.Service.ListWallets(ctx, userUUID, request)
	if err != nil {
		return response.BuildErrorResponse(c, err)
	}

	responses := make([]dto.WalletResponse, len(data))
	for i, wallet := range data {
		responses[i] = *dto.MapToWalletResponse(&wallet)
	}

	meta := helper.NewMetadata(request.Page, request.Limit, len(data), int(total))
	return response.BuildSuccessResponse(c, http.StatusOK, "Daftar wallet berhasil diambil", responses, meta)
}

// GetWallet gets a specific wallet
func (h *WalletController) GetWallet(c echo.Context) error {
	var (
		ctx    = c.Request().Context()
		userID = c.Get("user_id").(string)
	)

	userUUID, err := uuid.Parse(userID)
	if err != nil {
		return response.BuildErrorResponse(c, response.ErrUnauthorized)
	}

	walletID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		return response.BuildErrorResponse(c, response.ErrNotFound)
	}

	data, err := h.Service.GetWalletDetail(ctx, userUUID, walletID)
	if err != nil {
		return response.BuildErrorResponse(c, err)
	}

	return response.BuildSuccessResponse(c, http.StatusOK, "Detail wallet berhasil diambil", dto.MapToWalletResponse(data), nil)
}

// UpdateWallet updates wallet status
func (h *WalletController) UpdateWallet(c echo.Context) error {
	var (
		ctx     = c.Request().Context()
		request dto.UpdateWalletRequest
		userID  = c.Get("user_id").(string)
	)

	userUUID, err := uuid.Parse(userID)
	if err != nil {
		return response.BuildErrorResponse(c, response.ErrUnauthorized)
	}

	walletID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		return response.BuildErrorResponse(c, response.ErrNotFound)
	}

	if err := helper.BindRequest(c, &request, false); err != nil {
		return response.BuildErrorResponse(c, err)
	}

	data, err := h.Service.UpdateWallet(ctx, userUUID, walletID, request)
	if err != nil {
		return response.BuildErrorResponse(c, err)
	}

	return response.BuildSuccessResponse(c, http.StatusOK, "Wallet berhasil diupdate", dto.MapToWalletResponse(data), nil)
}

// SuspendWallet suspends a wallet
func (h *WalletController) SuspendWallet(c echo.Context) error {
	var (
		ctx    = c.Request().Context()
		userID = c.Get("user_id").(string)
	)

	userUUID, err := uuid.Parse(userID)
	if err != nil {
		return response.BuildErrorResponse(c, response.ErrUnauthorized)
	}

	walletID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		return response.BuildErrorResponse(c, response.ErrNotFound)
	}

	data, err := h.Service.SuspendWallet(ctx, userUUID, walletID)
	if err != nil {
		return response.BuildErrorResponse(c, err)
	}

	return response.BuildSuccessResponse(c, http.StatusOK, "Wallet berhasil ditangguhkan", dto.MapToWalletResponse(data), nil)
}

// DeleteWallet deletes a wallet
func (h *WalletController) DeleteWallet(c echo.Context) error {
	var (
		ctx    = c.Request().Context()
		userID = c.Get("user_id").(string)
	)

	userUUID, err := uuid.Parse(userID)
	if err != nil {
		return response.BuildErrorResponse(c, response.ErrUnauthorized)
	}

	walletID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		return response.BuildErrorResponse(c, response.ErrNotFound)
	}

	if err := h.Service.DeleteWallet(ctx, userUUID, walletID); err != nil {
		return response.BuildErrorResponse(c, err)
	}

	return response.BuildSuccessResponse(c, http.StatusOK, "Wallet berhasil dihapus", nil, nil)
}
