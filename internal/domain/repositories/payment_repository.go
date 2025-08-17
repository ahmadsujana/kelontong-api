package repositories

import "api-kelontong/internal/domain/entities"

type PaymentRepository interface {
	Create(payment *entities.Payment) error
	GetByID(id uint) (*entities.Payment, error)
	GetByTransactionID(transactionID uint) ([]entities.Payment, error)
	GetAll() ([]entities.Payment, error)
	Update(payment *entities.Payment) error
	Delete(id uint) error
}