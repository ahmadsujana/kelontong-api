package handlers

import (
	"api-kelontong/internal/domain/entities"
	"api-kelontong/internal/usecases"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
)

type StockHistoryHandler struct {
	stockHistoryUsecase *usecases.StockHistoryUsecase
}

func NewStockHistoryHandler(stockHistoryUsecase *usecases.StockHistoryUsecase) *StockHistoryHandler {
	return &StockHistoryHandler{
		stockHistoryUsecase: stockHistoryUsecase,
	}
}

// GetAllStockHistory godoc
// @Summary Get all stock history
// @Description Get all stock movement history (Manager+)
// @Tags stock-history
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param start_date query string false "Start date (YYYY-MM-DD)"
// @Param end_date query string false "End date (YYYY-MM-DD)"
// @Success 200 {array} entities.StockHistory
// @Router /stock-history [get]
func (h *StockHistoryHandler) GetAllStockHistory(c *gin.Context) {
	startDateStr := c.Query("start_date")
	endDateStr := c.Query("end_date")

	var histories []entities.StockHistory
	var err error

	if startDateStr != "" && endDateStr != "" {
		startDate, err1 := time.Parse("2006-01-02", startDateStr)
		endDate, err2 := time.Parse("2006-01-02", endDateStr)
		
		if err1 != nil || err2 != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid date format"})
			return
		}
		
		histories, err = h.stockHistoryUsecase.GetStockHistoryByDateRange(startDate, endDate)
	} else {
		histories, err = h.stockHistoryUsecase.GetAllStockHistory()
	}

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, histories)
}

// GetStockHistoryByProduct godoc
// @Summary Get stock history by product
// @Description Get stock movement history for specific product (Manager+)
// @Tags stock-history
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param product_id path int true "Product ID"
// @Success 200 {array} entities.StockHistory
// @Router /stock-history/product/{product_id} [get]
func (h *StockHistoryHandler) GetStockHistoryByProduct(c *gin.Context) {
	productID, err := strconv.ParseUint(c.Param("product_id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid product ID"})
		return
	}

	histories, err := h.stockHistoryUsecase.GetStockHistoryByProduct(uint(productID))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, histories)
}

// AdjustStock godoc
// @Summary Adjust product stock
// @Description Manually adjust product stock (Manager+)
// @Tags stock-history
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param adjustment body entities.StockAdjustmentRequest true "Stock adjustment data"
// @Success 200 {object} map[string]string
// @Failure 400 {object} map[string]string
// @Router /stock-history/adjust [post]
func (h *StockHistoryHandler) AdjustStock(c *gin.Context) {
	var req entities.StockAdjustmentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	userID, _ := c.Get("user_id")
	createdBy := userID.(uint)

	if err := h.stockHistoryUsecase.AdjustStock(&req, createdBy); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Stock adjusted successfully"})
}