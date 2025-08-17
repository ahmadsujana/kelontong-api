package entities

import (
	"time"
	"gorm.io/gorm"
)

type StockMovementType string

const (
	StockMovementIn     StockMovementType = "in"
	StockMovementOut    StockMovementType = "out"
	StockMovementAdjust StockMovementType = "adjust"
)

type StockHistory struct {
	ID            uint              `json:"id" gorm:"primaryKey"`
	ProductID     uint              `json:"product_id" gorm:"not null"`
	Product       Product           `json:"product" gorm:"foreignKey:ProductID"`
	MovementType  StockMovementType `json:"movement_type" gorm:"not null"`
	Quantity      int               `json:"quantity" gorm:"not null"`
	StockBefore   int               `json:"stock_before" gorm:"not null"`
	StockAfter    int               `json:"stock_after" gorm:"not null"`
	Reference     string            `json:"reference"`
	ReferenceID   *uint             `json:"reference_id"`
	Notes         string            `json:"notes"`
	CreatedBy     uint              `json:"created_by"`
	CreatedAt     time.Time         `json:"created_at"`
	UpdatedAt     time.Time         `json:"updated_at"`
	DeletedAt     gorm.DeletedAt    `json:"-" gorm:"index"`
}

