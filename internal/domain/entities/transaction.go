package entities

import (
	"time"
	"gorm.io/gorm"
)

type TransactionType string

const (
	TransactionTypeSale     TransactionType = "sale"
	TransactionTypePurchase TransactionType = "purchase"
)

type PaymentStatus string

const (
	PaymentStatusPending   PaymentStatus = "pending"
	PaymentStatusPartial   PaymentStatus = "partial"
	PaymentStatusPaid      PaymentStatus = "paid"
	PaymentStatusOverpaid  PaymentStatus = "overpaid"
)

type Transaction struct {
	ID            uint                `json:"id" gorm:"primaryKey"`
	Type          TransactionType     `json:"type" gorm:"not null"`
	TotalAmount   float64             `json:"total_amount" gorm:"not null"`
	PaidAmount    float64             `json:"paid_amount" gorm:"default:0"`
	PaymentStatus PaymentStatus       `json:"payment_status" gorm:"default:'pending'"`
	Date          time.Time           `json:"date" gorm:"not null"`
	Details       []TransactionDetail `json:"details" gorm:"foreignKey:TransactionID"`
	Payments      []Payment           `json:"payments" gorm:"foreignKey:TransactionID"`
	CreatedAt     time.Time           `json:"created_at"`
	UpdatedAt     time.Time           `json:"updated_at"`
	DeletedAt     gorm.DeletedAt      `json:"-" gorm:"index"`
}

type TransactionDetail struct {
	ID            uint           `json:"id" gorm:"primaryKey"`
	TransactionID uint           `json:"transaction_id" gorm:"not null"`
	ProductID     uint           `json:"product_id" gorm:"not null"`
	Product       Product        `json:"product" gorm:"foreignKey:ProductID"`
	Quantity      int            `json:"quantity" gorm:"not null"`
	UnitPrice     float64        `json:"unit_price" gorm:"not null"`
	UnitCost      float64        `json:"unit_cost" gorm:"not null;default:0"`
	Subtotal      float64        `json:"subtotal" gorm:"not null"`
	CreatedAt     time.Time      `json:"created_at"`
	UpdatedAt     time.Time      `json:"updated_at"`
	DeletedAt     gorm.DeletedAt `json:"-" gorm:"index"`
}

type CreateTransactionRequest struct {
	Type    TransactionType                `json:"type" binding:"required"`
	Details []CreateTransactionDetailRequest `json:"details" binding:"required,min=1"`
}

type CreateTransactionDetailRequest struct {
	ProductID uint `json:"product_id" binding:"required"`
	Quantity  int  `json:"quantity" binding:"required,min=1"`
}