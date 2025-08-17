package entities

import "time"

type ProfitLossReport struct {
	Period       string  `json:"period"`
	Revenue      float64 `json:"revenue"`
	COGS         float64 `json:"cogs"`
	GrossProfit  float64 `json:"gross_profit"`
	NetProfit    float64 `json:"net_profit"`
	GeneratedAt  time.Time `json:"generated_at"`
}

type BalanceSheet struct {
	Period      string  `json:"period"`
	Assets      Assets  `json:"assets"`
	Liabilities float64 `json:"liabilities"`
	Equity      float64 `json:"equity"`
	GeneratedAt time.Time `json:"generated_at"`
}

type Assets struct {
	Cash      float64 `json:"cash"`
	Inventory float64 `json:"inventory"`
	Total     float64 `json:"total"`
}

type StockReport struct {
	ProductID   uint    `json:"product_id"`
	ProductName string  `json:"product_name"`
	Barcode     string  `json:"barcode"`
	Stock       int     `json:"stock"`
	Status      string  `json:"status"`
}