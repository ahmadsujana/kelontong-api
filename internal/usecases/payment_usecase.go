package usecases

import (
	"api-kelontong/internal/domain/entities"
	"api-kelontong/internal/domain/repositories"
	"errors"
)

type PaymentUsecase struct {
	paymentRepo     repositories.PaymentRepository
	transactionRepo repositories.TransactionRepository
}

func NewPaymentUsecase(paymentRepo repositories.PaymentRepository, transactionRepo repositories.TransactionRepository) *PaymentUsecase {
	return &PaymentUsecase{
		paymentRepo:     paymentRepo,
		transactionRepo: transactionRepo,
	}
}

func (uc *PaymentUsecase) CreatePayment(req *entities.CreatePaymentRequest, createdBy uint) (*entities.Payment, error) {
	transaction, err := uc.transactionRepo.GetByID(req.TransactionID)
	if err != nil {
		return nil, errors.New("transaction not found")
	}

	if transaction.PaymentStatus == entities.PaymentStatusPaid {
		return nil, errors.New("transaction already fully paid")
	}

	remainingAmount := transaction.TotalAmount - transaction.PaidAmount
	if req.Amount > remainingAmount {
		return nil, errors.New("payment amount exceeds remaining balance")
	}

	payment := &entities.Payment{
		TransactionID: req.TransactionID,
		Amount:        req.Amount,
		Method:        req.Method,
		Notes:         req.Notes,
		CreatedBy:     createdBy,
	}

	if err := uc.paymentRepo.Create(payment); err != nil {
		return nil, err
	}

	// Update transaction payment status
	newPaidAmount := transaction.PaidAmount + req.Amount
	var newStatus entities.PaymentStatus

	if newPaidAmount >= transaction.TotalAmount {
		newStatus = entities.PaymentStatusPaid
	} else if newPaidAmount > 0 {
		newStatus = entities.PaymentStatusPartial
	} else {
		newStatus = entities.PaymentStatusPending
	}

	transaction.PaidAmount = newPaidAmount
	transaction.PaymentStatus = newStatus
	uc.transactionRepo.Update(transaction)

	return payment, nil
}

func (uc *PaymentUsecase) GetPaymentsByTransaction(transactionID uint) ([]entities.Payment, error) {
	return uc.paymentRepo.GetByTransactionID(transactionID)
}

func (uc *PaymentUsecase) GetAllPayments() ([]entities.Payment, error) {
	return uc.paymentRepo.GetAll()
}

func (uc *PaymentUsecase) GetPaymentByID(id uint) (*entities.Payment, error) {
	return uc.paymentRepo.GetByID(id)
}