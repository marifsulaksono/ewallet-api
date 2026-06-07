package v1

import (
	"github.com/labstack/echo/v4"
	controller "github.com/marifsulaksono/ewallet-api/internal/api/controller/v1"
	"github.com/marifsulaksono/ewallet-api/internal/api/middleware"
)

func TransactionRoutes(api *echo.Group, ctrl *controller.TransactionController) {
	// Root routes for transfers and single transaction detail
	api.POST("/transfers", ctrl.Transfer, middleware.JWTMiddleware())
	api.GET("/transactions/:id", ctrl.GetTransactionDetail, middleware.JWTMiddleware())
}
