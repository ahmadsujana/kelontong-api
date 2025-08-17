package repositories

import "api-kelontong/internal/domain/entities"

type ProductRepository interface {
	Create(product *entities.Product) error
	GetByID(id uint) (*entities.Product, error)
	GetByBarcode(barcode string) (*entities.Product, error)
	GetAll() ([]entities.Product, error)
	GetAllWithFilter(filter entities.ProductFilter) (*entities.ProductListResponse, error)
	Update(product *entities.Product) error
	Delete(id uint) error
	UpdateStock(id uint, quantity int) error
	GetLowStock() ([]entities.Product, error)
	GetUniqueCategories() ([]string, error)
}