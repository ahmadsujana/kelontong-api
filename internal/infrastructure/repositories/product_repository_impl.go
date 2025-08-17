package repositories

import (
	"api-kelontong/internal/domain/entities"
	"api-kelontong/internal/domain/repositories"
	"strconv"
	"gorm.io/gorm"
)

type productRepositoryImpl struct {
	db *gorm.DB
}

func NewProductRepository(db *gorm.DB) repositories.ProductRepository {
	return &productRepositoryImpl{db: db}
}

func (r *productRepositoryImpl) Create(product *entities.Product) error {
	return r.db.Create(product).Error
}

func (r *productRepositoryImpl) GetByID(id uint) (*entities.Product, error) {
	var product entities.Product
	err := r.db.First(&product, id).Error
	return &product, err
}

func (r *productRepositoryImpl) GetByBarcode(barcode string) (*entities.Product, error) {
	var product entities.Product
	err := r.db.Where("barcode = ?", barcode).First(&product).Error
	return &product, err
}

func (r *productRepositoryImpl) GetAll() ([]entities.Product, error) {
	var products []entities.Product
	err := r.db.Preload("Category").Find(&products).Error
	return products, err
}

func (r *productRepositoryImpl) GetAllWithFilter(filter entities.ProductFilter) (*entities.ProductListResponse, error) {
	var products []entities.Product
	var total int64
	
	page := 1
	limit := 10
	
	if filter.Page != "" {
		if p, err := strconv.Atoi(filter.Page); err == nil && p > 0 {
			page = p
		}
	}
	
	if filter.Limit != "" {
		if l, err := strconv.Atoi(filter.Limit); err == nil && l > 0 {
			limit = l
		}
	}
	
	query := r.db.Model(&entities.Product{}).Preload("Category")
	
	if filter.Search != "" {
		query = query.Where("name LIKE ? OR barcode LIKE ?", "%"+filter.Search+"%", "%"+filter.Search+"%")
	}
	
	if filter.Category != "" {
		query = query.Joins("JOIN categories ON products.category_id = categories.id").Where("categories.name = ?", filter.Category)
	}
	
	query.Count(&total)
	
	offset := (page - 1) * limit
	err := query.Offset(offset).Limit(limit).Find(&products).Error
	
	totalPages := int((total + int64(limit) - 1) / int64(limit))
	
	return &entities.ProductListResponse{
		Data:       products,
		Total:      total,
		Page:       page,
		Limit:      limit,
		TotalPages: totalPages,
	}, err
}

func (r *productRepositoryImpl) Update(product *entities.Product) error {
	return r.db.Save(product).Error
}

func (r *productRepositoryImpl) Delete(id uint) error {
	return r.db.Delete(&entities.Product{}, id).Error
}

func (r *productRepositoryImpl) UpdateStock(id uint, quantity int) error {
	return r.db.Model(&entities.Product{}).Where("id = ?", id).Update("stock", gorm.Expr("stock + ?", quantity)).Error
}

func (r *productRepositoryImpl) GetLowStock() ([]entities.Product, error) {
	var products []entities.Product
	err := r.db.Where("stock < 10").Find(&products).Error
	return products, err
}

func (r *productRepositoryImpl) GetUniqueCategories() ([]string, error) {
	var categories []string
	err := r.db.Model(&entities.Category{}).Where("is_active = ?", true).Pluck("name", &categories).Error
	return categories, err
}