package entities

import (
	"time"
	"gorm.io/gorm"
)

type PaymentMethod string

const (
	PaymentMethodCash     PaymentMethod = "cash"
	PaymentMethodTransfer PaymentMethod = "transfer"
	PaymentMethodCard     PaymentMethod = "card"
)

type Payment struct {
	ID            uint          `json:"id" gorm:"primaryKey"`
	TransactionID uint          `json:"transaction_id" gorm:"not null"`
	Amount        float64       `json:"amount" gorm:"not null"`
	Method        PaymentMethod `json:"method" gorm:"not null"`
	Notes         string        `json:"notes"`
	CreatedBy     uint          `json:"created_by"`
	CreatedAt     time.Time     `json:"created_at"`
	UpdatedAt     time.Time     `json:"updated_at"`
	DeletedAt     gorm.DeletedAt `json:"-" gorm:"index"`
}

type CreatePaymentRequest struct {
	TransactionID uint          `json:"transaction_id" binding:"required"`
	Amount        float64       `json:"amount" binding:"required,gt=0"`
	Method        PaymentMethod `json:"method" binding:"required"`
	Notes         string        `json:"notes"`
}