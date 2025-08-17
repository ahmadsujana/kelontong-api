package repositories

import "api-kelontong/internal/domain/entities"

type UserRepository interface {
	Create(user *entities.User) error
	GetByID(id uint) (*entities.User, error)
	GetByUsername(username string) (*entities.User, error)
	GetByEmail(email string) (*entities.User, error)
	GetAll() ([]entities.User, error)
	GetAllWithFilter(page, limit, search string) ([]entities.User, int64, error)
	Update(user *entities.User) error
	Delete(id uint) error
}