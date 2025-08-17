package repositories

import (
	"api-kelontong/internal/domain/entities"
	"api-kelontong/internal/domain/repositories"
	"strconv"
	"time"
	"gorm.io/gorm"
)

type transactionRepositoryImpl struct {
	db *gorm.DB
}

func NewTransactionRepository(db *gorm.DB) repositories.TransactionRepository {
	return &transactionRepositoryImpl{db: db}
}

func (r *transactionRepositoryImpl) Create(transaction *entities.Transaction) error {
	return r.db.Create(transaction).Error
}

func (r *transactionRepositoryImpl) GetByID(id uint) (*entities.Transaction, error) {
	var transaction entities.Transaction
	err := r.db.Preload("Details.Product").First(&transaction, id).Error
	return &transaction, err
}

func (r *transactionRepositoryImpl) GetAll() ([]entities.Transaction, error) {
	var transactions []entities.Transaction
	err := r.db.Preload("Details.Product").Find(&transactions).Error
	return transactions, err
}

func (r *transactionRepositoryImpl) GetByDateRange(startDate, endDate time.Time) ([]entities.Transaction, error) {
	var transactions []entities.Transaction
	err := r.db.Preload("Details.Product").Where("date BETWEEN ? AND ?", startDate, endDate).Find(&transactions).Error
	return transactions, err
}

func (r *transactionRepositoryImpl) GetByType(transactionType entities.TransactionType) ([]entities.Transaction, error) {
	var transactions []entities.Transaction
	err := r.db.Preload("Details.Product").Where("type = ?", transactionType).Find(&transactions).Error
	return transactions, err
}

func (r *transactionRepositoryImpl) Update(transaction *entities.Transaction) error {
	return r.db.Save(transaction).Error
}

func (r *transactionRepositoryImpl) GetAllWithFilter(page, limit, search string) ([]entities.Transaction, int64, error) {
	var transactions []entities.Transaction
	var total int64

	query := r.db.Model(&entities.Transaction{}).Preload("Details.Product")

	if search != "" {
		query = query.Where("type LIKE ? OR CAST(total_amount AS CHAR) LIKE ?", "%"+search+"%", "%"+search+"%")
	}

	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	pageInt := 1
	limitInt := 10
	if page != "" {
		if p, err := strconv.Atoi(page); err == nil {
			pageInt = p
		}
	}
	if limit != "" {
		if l, err := strconv.Atoi(limit); err == nil {
			limitInt = l
		}
	}

	offset := (pageInt - 1) * limitInt
	err := query.Order("date DESC").Offset(offset).Limit(limitInt).Find(&transactions).Error

	return transactions, total, err
}

func (r *transactionRepositoryImpl) CreatePayment(payment *entities.Payment) error {
	return r.db.Create(payment).Error
}