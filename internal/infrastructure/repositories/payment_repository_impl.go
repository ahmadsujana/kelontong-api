package repositories

import (
	"api-kelontong/internal/domain/entities"
	"api-kelontong/internal/domain/repositories"
	"gorm.io/gorm"
)

type paymentRepositoryImpl struct {
	db *gorm.DB
}

func NewPaymentRepository(db *gorm.DB) repositories.PaymentRepository {
	return &paymentRepositoryImpl{db: db}
}

func (r *paymentRepositoryImpl) Create(payment *entities.Payment) error {
	return r.db.Create(payment).Error
}

func (r *paymentRepositoryImpl) GetByID(id uint) (*entities.Payment, error) {
	var payment entities.Payment
	err := r.db.First(&payment, id).Error
	return &payment, err
}

func (r *paymentRepositoryImpl) GetByTransactionID(transactionID uint) ([]entities.Payment, error) {
	var payments []entities.Payment
	err := r.db.Where("transaction_id = ?", transactionID).Find(&payments).Error
	return payments, err
}

func (r *paymentRepositoryImpl) GetAll() ([]entities.Payment, error) {
	var payments []entities.Payment
	err := r.db.Find(&payments).Error
	return payments, err
}

func (r *paymentRepositoryImpl) Update(payment *entities.Payment) error {
	return r.db.Save(payment).Error
}

func (r *paymentRepositoryImpl) Delete(id uint) error {
	return r.db.Delete(&entities.Payment{}, id).Error
}