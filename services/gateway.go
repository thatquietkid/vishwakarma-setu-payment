package services

import (
	"errors"
	"fmt"

	"github.com/google/uuid"
)

// PaymentGateway Interface (The Contract)
type PaymentGateway interface {
	CreateOrder(amount float64, currency string) (string, error)
	VerifySignature(orderID, paymentID, signature string) bool
	TransferFunds(accountID string, amount float64) (string, error)
}

// MockGateway implements PaymentGateway
type MockGateway struct{}

func NewMockGateway() *MockGateway {
	return &MockGateway{}
}

// CreateOrder simulates creating an order on Razorpay server
func (m *MockGateway) CreateOrder(amount float64, currency string) (string, error) {
	// In real life, you'd hit https://api.razorpay.com/v1/orders
	mockOrderID := fmt.Sprintf("order_%s", uuid.New().String()[0:8])
	return mockOrderID, nil
}

// VerifySignature simulates checking the HMAC signature
func (m *MockGateway) VerifySignature(orderID, paymentID, signature string) bool {
	// Mock logic: If signature is "fail", we reject it.
	if signature == "fail" {
		return false
	}
	return true
}

// TransferFunds simulates the "Release Escrow" payout to the seller
func (m *MockGateway) TransferFunds(accountID string, amount float64) (string, error) {
	if amount <= 0 {
		return "", errors.New("invalid amount")
	}
	payoutID := fmt.Sprintf("payout_%s", uuid.New().String()[0:8])
	fmt.Printf("💰 [MOCK BANK] Transferred ₹%.2f to Account %s (Ref: %s)\n", amount, accountID, payoutID)
	return payoutID, nil
}