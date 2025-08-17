package repositories

import (
	"api-kelontong/internal/domain/entities"
	"time"
)

type TransactionRepository interface {
	Create(transaction *entities.Transaction) error
	GetByID(id uint) (*entities.Transaction, error)
	GetAll() ([]entities.Transaction, error)
	GetAllWithFilter(page, limit, search string) ([]entities.Transaction, int64, error)
	GetByDateRange(startDate, endDate time.Time) ([]entities.Transaction, error)
	GetByType(transactionType entities.TransactionType) ([]entities.Transaction, error)
	Update(transaction *entities.Transaction) error
	CreatePayment(payment *entities.Payment) error
}