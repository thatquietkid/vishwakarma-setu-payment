package controllers

import (
	"net/http"
	"fmt"
	"github.com/labstack/echo/v4"
	"github.com/vishwakarma-setu-payment/config"
	"github.com/vishwakarma-setu-payment/models"
	"github.com/vishwakarma-setu-payment/services"
)

// CHANGE: Explicitly define the type as the Interface, not the struct pointer
var gateway services.PaymentGateway = services.NewMockGateway()

type InitiatePaymentRequest struct {
	ReferenceID   string  `json:"reference_id"`   // The Machine/Rental ID
	ReferenceType string  `json:"reference_type"` // "rental", "sale"
	Amount        float64 `json:"amount"`
}

type VerifyPaymentRequest struct {
	OrderID   string `json:"order_id"`
	PaymentID string `json:"payment_id"`
	Signature string `json:"signature"`
}

// InitiatePayment - POST /api/payments/initiate
func InitiatePayment(c echo.Context) error {
	var req InitiatePaymentRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Invalid input"})
	}

	// 1. Create Order on Gateway
	orderID, err := gateway.CreateOrder(req.Amount, "INR")
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "Gateway error"})
	}

	// 2. Save local transaction record
	tx := models.Transaction{
		ReferenceID:    req.ReferenceID,
		ReferenceType:  req.ReferenceType,
		Amount:         req.Amount,
		GatewayOrderID: orderID,
		Status:         "created",
	}

	if err := config.DB.Create(&tx).Error; err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "Database error"})
	}

	return c.JSON(http.StatusOK, map[string]interface{}{
		"order_id": orderID,
		"amount":   req.Amount,
		"currency": "INR",
		"key_id":   "rzp_test_mock_key", // Mock key for frontend
	})
}

// VerifyPayment - POST /api/payments/verify
func VerifyPayment(c echo.Context) error {
	var req VerifyPaymentRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Invalid input"})
	}

	// 1. Verify Signature
	isValid := gateway.VerifySignature(req.OrderID, req.PaymentID, req.Signature)
	if !isValid {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Invalid payment signature"})
	}

	// 2. Find the transaction
	var tx models.Transaction
	if err := config.DB.Where("gateway_order_id = ?", req.OrderID).First(&tx).Error; err != nil {
		return c.JSON(http.StatusNotFound, map[string]string{"error": "Transaction not found"})
	}

	// 3. Update Status -> Funds are now in Escrow
	tx.GatewayPaymentID = req.PaymentID
	tx.GatewaySignature = req.Signature
	tx.Status = "captured_in_escrow"
	
	config.DB.Save(&tx)

	return c.JSON(http.StatusOK, map[string]string{
		"status": "success", 
		"message": "Payment verified and held in escrow",
	})
}

// ReleaseEscrow - POST /api/payments/release
func ReleaseEscrow(c echo.Context) error {
	type ReleaseRequest struct {
		OrderID         string `json:"order_id"`
		SellerAccountID string `json:"seller_account_id"`
	}
	var req ReleaseRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Invalid input"})
	}

	var tx models.Transaction
	if err := config.DB.Where("gateway_order_id = ?", req.OrderID).First(&tx).Error; err != nil {
		return c.JSON(http.StatusNotFound, map[string]string{"error": "Transaction not found"})
	}

	if tx.Status != "captured_in_escrow" {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "Funds not available for release"})
	}

	// 1. Calculate Platform Commission (e.g., 5%)
	payoutAmount := tx.Amount * 0.95 

	// 2. Transfer to Seller
	_, err := gateway.TransferFunds(req.SellerAccountID, payoutAmount)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "Payout failed"})
	}

	// 3. Update DB
	tx.Status = "released"
	tx.PayoutStatus = "paid_to_seller"
	config.DB.Save(&tx)

	return c.JSON(http.StatusOK, map[string]string{"status": "released", "amount_transferred": fmt.Sprintf("%.2f", payoutAmount)})
}