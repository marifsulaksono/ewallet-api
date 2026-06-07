package response

import (
	"fmt"
	"net/http"
)

type CustomError struct {
	StatusCode int
	Message    string
	Err        error
}

func (e *CustomError) Error() string {
	if e.Err != nil {
		return fmt.Sprintf("%s: %v", e.Message, e.Err)
	}
	return e.Message
}

func (e *CustomError) Unwrap() error {
	return e.Err
}

func NewCustomError(statusCode int, message string, err error) *CustomError {
	return &CustomError{
		StatusCode: statusCode,
		Message:    message,
		Err:        err,
	}
}

var (
	// Wallet errors
	ErrWalletNotFound  = NewCustomError(http.StatusNotFound, "Wallet tidak ditemukan", nil)
	ErrWalletNotEmpty  = NewCustomError(http.StatusBadRequest, "Wallet tidak kosong, tidak dapat dihapus", nil)
	ErrWalletSuspended = NewCustomError(http.StatusBadRequest, "Wallet sedang ditangguhkan", nil)
	ErrDuplicateWallet = NewCustomError(http.StatusConflict, "User sudah memiliki wallet dengan currency ini", nil)

	// Transaction errors
	ErrInsufficientBalance  = NewCustomError(http.StatusBadRequest, "Saldo tidak mencukupi", nil)
	ErrInvalidAmount        = NewCustomError(http.StatusBadRequest, "Nominal tidak valid", nil)
	ErrDuplicateTransaction = NewCustomError(http.StatusConflict, "Transaksi sudah diproses (Idempotency)", nil)

	// Generic errors
	ErrUnauthorized   = NewCustomError(http.StatusUnauthorized, "Tidak terotorisasi", nil)
	ErrForbidden      = NewCustomError(http.StatusForbidden, "Akses ditolak", nil)
	ErrNotFound       = NewCustomError(http.StatusNotFound, "Resource tidak ditemukan", nil)
	ErrConflict       = NewCustomError(http.StatusConflict, "Resource sudah ada", nil)
	ErrInternalServer = NewCustomError(http.StatusInternalServerError, "Terjadi kesalahan internal", nil)
)
