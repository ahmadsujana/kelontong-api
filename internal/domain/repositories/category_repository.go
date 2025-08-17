package repositories

import "api-kelontong/internal/domain/entities"

type CategoryRepository interface {
	Create(category *entities.Category) error
	GetByID(id uint) (*entities.Category, error)
	GetByName(name string) (*entities.Category, error)
	GetAll() ([]entities.Category, error)
	Update(category *entities.Category) error
	Delete(id uint) error
}