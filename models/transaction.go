package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Transaction struct {
	ID              uuid.UUID `gorm:"type:uuid;primary_key;" json:"id"`
	
	// Links to the core backend entities (reference only)
	ReferenceID     string    `gorm:"type:varchar(100);index" json:"reference_id"` // e.g. MachineID or RentalID
	ReferenceType   string    `gorm:"type:varchar(50)" json:"reference_type"`      // "machine_sale", "rental_booking", "security_deposit"
	
	// Payment Details
	Amount          float64   `gorm:"type:decimal(10,2);not null" json:"amount"`
	Currency        string    `gorm:"type:varchar(10);default:'INR'" json:"currency"`
	
	// Gateway Details (Razorpay/Mock)
	GatewayOrderID  string    `gorm:"type:varchar(100)" json:"gateway_order_id"`
	GatewayPaymentID string   `gorm:"type:varchar(100)" json:"gateway_payment_id"`
	GatewaySignature string   `gorm:"type:varchar(255)" json:"gateway_signature"`

	// Escrow Status
	Status          string    `gorm:"type:varchar(50);default:'created'" json:"status"` // created, authorized, captured, released, refunded
	PayoutStatus    string    `gorm:"type:varchar(50);default:'pending'" json:"payout_status"` // pending, paid_to_seller

	CreatedAt       time.Time `json:"created_at"`
	UpdatedAt       time.Time `json:"updated_at"`
}

func (t *Transaction) BeforeCreate(tx *gorm.DB) (err error) {
	t.ID = uuid.New()
	return
}