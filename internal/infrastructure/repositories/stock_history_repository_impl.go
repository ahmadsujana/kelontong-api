package repositories

import (
	"api-kelontong/internal/domain/entities"
	"api-kelontong/internal/domain/repositories"
	"time"
	"gorm.io/gorm"
)

type stockHistoryRepositoryImpl struct {
	db *gorm.DB
}

func NewStockHistoryRepository(db *gorm.DB) repositories.StockHistoryRepository {
	return &stockHistoryRepositoryImpl{db: db}
}

func (r *stockHistoryRepositoryImpl) Create(stockHistory *entities.StockHistory) error {
	return r.db.Create(stockHistory).Error
}

func (r *stockHistoryRepositoryImpl) GetByProductID(productID uint) ([]entities.StockHistory, error) {
	var histories []entities.StockHistory
	err := r.db.Preload("Product.Category").Where("product_id = ?", productID).Order("created_at DESC").Find(&histories).Error
	return histories, err
}

func (r *stockHistoryRepositoryImpl) GetByDateRange(startDate, endDate time.Time) ([]entities.StockHistory, error) {
	var histories []entities.StockHistory
	err := r.db.Preload("Product.Category").Where("created_at BETWEEN ? AND ?", startDate, endDate).Order("created_at DESC").Find(&histories).Error
	return histories, err
}

func (r *stockHistoryRepositoryImpl) GetAll() ([]entities.StockHistory, error) {
	var histories []entities.StockHistory
	err := r.db.Preload("Product.Category").Order("created_at DESC").Find(&histories).Error
	return histories, err
}