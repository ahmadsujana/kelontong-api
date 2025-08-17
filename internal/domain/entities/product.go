package entities

import (
	"time"
	"gorm.io/gorm"
)

type Product struct {
	ID          uint           `json:"id" gorm:"primaryKey"`
	Name        string         `json:"name" gorm:"not null"`
	Barcode     string         `json:"barcode" gorm:"unique;not null"`
	Price       float64        `json:"price" gorm:"not null"`
	Cost        float64        `json:"cost" gorm:"not null"`
	Stock       int            `json:"stock" gorm:"default:0"`
	CategoryID  *uint          `json:"category_id" gorm:"index"`
	Category    *Category      `json:"category" gorm:"foreignKey:CategoryID"`
	Description string         `json:"description"`
	CreatedAt   time.Time      `json:"created_at"`
	UpdatedAt   time.Time      `json:"updated_at"`
	DeletedAt   gorm.DeletedAt `json:"-" gorm:"index"`
}

type ProductFilter struct {
	Page     string `json:"page"`
	Limit    string `json:"limit"`
	Search   string `json:"search"`
	Category string `json:"category"`
}

type ProductListResponse struct {
	Data       []Product `json:"data"`
	Total      int64     `json:"total"`
	Page       int       `json:"page"`
	Limit      int       `json:"limit"`
	TotalPages int       `json:"total_pages"`
}