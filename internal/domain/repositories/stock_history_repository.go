package repositories

import (
	"api-kelontong/internal/domain/entities"
	"time"
)

type StockHistoryRepository interface {
	Create(stockHistory *entities.StockHistory) error
	GetByProductID(productID uint) ([]entities.StockHistory, error)
	GetByDateRange(startDate, endDate time.Time) ([]entities.StockHistory, error)
	GetAll() ([]entities.StockHistory, error)
}