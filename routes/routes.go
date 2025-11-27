package routes

import (
	"github.com/labstack/echo/v4"
	"github.com/vishwakarma-setu-payment/controllers"
)

func RegisterRoutes(e *echo.Echo) {
	api := e.Group("/api/payments")

	api.GET("/health", func(c echo.Context) error {
		return c.String(200, "Payment Service Healthy")
	})

	api.POST("/initiate", controllers.InitiatePayment)
	api.POST("/verify", controllers.VerifyPayment)
	api.POST("/release", controllers.ReleaseEscrow) // Should be protected/internal call only
}