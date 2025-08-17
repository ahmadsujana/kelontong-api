package repositories

import (
	"api-kelontong/internal/domain/entities"
	"api-kelontong/internal/domain/repositories"
	"gorm.io/gorm"
)

type categoryRepositoryImpl struct {
	db *gorm.DB
}

func NewCategoryRepository(db *gorm.DB) repositories.CategoryRepository {
	return &categoryRepositoryImpl{db: db}
}

func (r *categoryRepositoryImpl) Create(category *entities.Category) error {
	return r.db.Create(category).Error
}

func (r *categoryRepositoryImpl) GetByID(id uint) (*entities.Category, error) {
	var category entities.Category
	err := r.db.First(&category, id).Error
	return &category, err
}

func (r *categoryRepositoryImpl) GetByName(name string) (*entities.Category, error) {
	var category entities.Category
	err := r.db.Where("name = ?", name).First(&category).Error
	return &category, err
}

func (r *categoryRepositoryImpl) GetAll() ([]entities.Category, error) {
	var categories []entities.Category
	err := r.db.Where("is_active = ?", true).Find(&categories).Error
	return categories, err
}

func (r *categoryRepositoryImpl) Update(category *entities.Category) error {
	return r.db.Save(category).Error
}

func (r *categoryRepositoryImpl) Delete(id uint) error {
	return r.db.Delete(&entities.Category{}, id).Error
}