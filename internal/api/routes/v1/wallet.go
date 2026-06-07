package v1

import (
	"github.com/labstack/echo/v4"
	controller "github.com/marifsulaksono/ewallet-api/internal/api/controller/v1"
	"github.com/marifsulaksono/ewallet-api/internal/api/middleware"
)

func WalletRoutes(api *echo.Group, walletCtrl *controller.WalletController, transCtrl *controller.TransactionController) {
	wallets := api.Group("/wallets", middleware.JWTMiddleware())

	// Basic CRUD
	wallets.POST("", walletCtrl.CreateWallet)
	wallets.GET("", walletCtrl.ListWallets)
	wallets.GET("/:id", walletCtrl.GetWallet)
	wallets.PATCH("/:id", walletCtrl.UpdateWallet)
	wallets.DELETE("/:id", walletCtrl.DeleteWallet)
	wallets.PATCH("/:id/suspend", walletCtrl.SuspendWallet)

	// Nested Transactions
	wallets.POST("/:id/topups", transCtrl.Topup)
	wallets.POST("/:id/payments", transCtrl.Payment)
	wallets.GET("/:id/transactions", transCtrl.ListTransactions)
}
