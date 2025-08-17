package usecases

import (
	"api-kelontong/internal/domain/entities"
	"api-kelontong/internal/domain/repositories"
	"errors"
	"time"
)

type StockHistoryUsecase struct {
	stockHistoryRepo repositories.StockHistoryRepository
	productRepo      repositories.ProductRepository
}

func NewStockHistoryUsecase(stockHistoryRepo repositories.StockHistoryRepository, productRepo repositories.ProductRepository) *StockHistoryUsecase {
	return &StockHistoryUsecase{
		stockHistoryRepo: stockHistoryRepo,
		productRepo:      productRepo,
	}
}

func (uc *StockHistoryUsecase) RecordStockMovement(productID uint, movementType entities.StockMovementType, quantity int, reference string, referenceID *uint, notes string, createdBy uint) error {
	product, err := uc.productRepo.GetByID(productID)
	if err != nil {
		return errors.New("product not found")
	}

	stockBefore := product.Stock
	stockAfter := stockBefore

	switch movementType {
	case entities.StockMovementIn:
		stockAfter = stockBefore + quantity
	case entities.StockMovementOut:
		stockAfter = stockBefore - quantity
		if stockAfter < 0 {
			return errors.New("insufficient stock")
		}
	case entities.StockMovementAdjust:
		stockAfter = quantity
	}

	// Update product stock
	product.Stock = stockAfter
	if err := uc.productRepo.Update(product); err != nil {
		return err
	}

	// Record stock history
	stockHistory := &entities.StockHistory{
		ProductID:    productID,
		MovementType: movementType,
		Quantity:     quantity,
		StockBefore:  stockBefore,
		StockAfter:   stockAfter,
		Reference:    reference,
		ReferenceID:  referenceID,
		Notes:        notes,
		CreatedBy:    createdBy,
	}

	return uc.stockHistoryRepo.Create(stockHistory)
}

func (uc *StockHistoryUsecase) GetStockHistoryByProduct(productID uint) ([]entities.StockHistory, error) {
	return uc.stockHistoryRepo.GetByProductID(productID)
}

func (uc *StockHistoryUsecase) GetStockHistoryByDateRange(startDate, endDate time.Time) ([]entities.StockHistory, error) {
	return uc.stockHistoryRepo.GetByDateRange(startDate, endDate)
}

func (uc *StockHistoryUsecase) GetAllStockHistory() ([]entities.StockHistory, error) {
	return uc.stockHistoryRepo.GetAll()
}

func (uc *StockHistoryUsecase) AdjustStock(req *entities.StockAdjustmentRequest, createdBy uint) error {
	return uc.RecordStockMovement(
		req.ProductID,
		entities.StockMovementAdjust,
		req.Quantity,
		"manual_adjustment",
		nil,
		req.Notes,
		createdBy,
	)
}