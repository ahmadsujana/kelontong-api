package entities

type StockAdjustmentRequest struct {
	ProductID uint `json:"product_id" binding:"required"`
	Quantity  int  `json:"quantity" binding:"required"`
	Notes     string `json:"notes"`
}