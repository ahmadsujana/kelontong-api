package usecases

import (
	"api-kelontong/internal/domain/entities"
	"api-kelontong/internal/domain/repositories"
	"errors"
	"time"
)

type TransactionUsecase struct {
	transactionRepo repositories.TransactionRepository
	productRepo     repositories.ProductRepository
}

func NewTransactionUsecase(transactionRepo repositories.TransactionRepository, productRepo repositories.ProductRepository) *TransactionUsecase {
	return &TransactionUsecase{
		transactionRepo: transactionRepo,
		productRepo:     productRepo,
	}
}

func (uc *TransactionUsecase) CreateTransaction(transaction *entities.Transaction) error {
	if len(transaction.Details) == 0 {
		return errors.New("transaction details are required")
	}

	var totalAmount float64
	for i, detail := range transaction.Details {
		product, err := uc.productRepo.GetByID(detail.ProductID)
		if err != nil {
			return err
		}

		if transaction.Type == entities.TransactionTypeSale && product.Stock < detail.Quantity {
			return errors.New("insufficient stock for product: " + product.Name)
		}

		detail.UnitPrice = product.Price
		detail.Subtotal = detail.UnitPrice * float64(detail.Quantity)
		totalAmount += detail.Subtotal
		transaction.Details[i] = detail

		// Update stock
		stockChange := detail.Quantity
		if transaction.Type == entities.TransactionTypeSale {
			stockChange = -stockChange
		}
		uc.productRepo.UpdateStock(product.ID, stockChange)
	}

	transaction.TotalAmount = totalAmount
	transaction.Date = time.Now()

	return uc.transactionRepo.Create(transaction)
}



func (uc *TransactionUsecase) GetAllTransactionsWithFilter(page, limit, search string) ([]entities.Transaction, int64, error) {
	return uc.transactionRepo.GetAllWithFilter(page, limit, search)
}

func (uc *TransactionUsecase) CreateTransactionFromRequest(req *entities.CreateTransactionRequest) (*entities.Transaction, error) {
	transaction := &entities.Transaction{
		Type: req.Type,
		Date: time.Now(),
	}

	var totalAmount float64
	for _, detailReq := range req.Details {
		product, err := uc.productRepo.GetByID(detailReq.ProductID)
		if err != nil {
			return nil, errors.New("Produk tidak ditemukan")
		}

		if req.Type == entities.TransactionTypeSale && product.Stock < detailReq.Quantity {
			return nil, errors.New("Stok tidak mencukupi untuk produk: " + product.Name)
		}

		unitPrice := product.Price
		if req.Type == entities.TransactionTypePurchase {
			unitPrice = product.Cost
		}

		subtotal := unitPrice * float64(detailReq.Quantity)
		totalAmount += subtotal

		detail := entities.TransactionDetail{
			ProductID: detailReq.ProductID,
			Quantity:  detailReq.Quantity,
			UnitPrice: unitPrice,
			UnitCost:  product.Cost,
			Subtotal:  subtotal,
		}
		transaction.Details = append(transaction.Details, detail)

		// Update stock
		stockChange := detailReq.Quantity
		if req.Type == entities.TransactionTypeSale {
			stockChange = -stockChange
		}
		uc.productRepo.UpdateStock(product.ID, stockChange)
	}

	transaction.TotalAmount = totalAmount

	if err := uc.transactionRepo.Create(transaction); err != nil {
		return nil, err
	}

	// Create cash payment for sale transactions
	if req.Type == entities.TransactionTypeSale {
		payment := &entities.Payment{
			TransactionID: transaction.ID,
			Amount:        transaction.TotalAmount,
			Method:        entities.PaymentMethodCash,
			Notes:         "Cash payment for sale transaction",
		}
		uc.transactionRepo.CreatePayment(payment)
	}

	return transaction, nil
}