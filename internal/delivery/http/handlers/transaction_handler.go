package handlers

import (
	"api-kelontong/internal/delivery/http/response"
	"api-kelontong/internal/domain/entities"
	"api-kelontong/internal/usecases"
	"net/http"

	"github.com/gin-gonic/gin"
)

type TransactionHandler struct {
	transactionUsecase *usecases.TransactionUsecase
}

func NewTransactionHandler(transactionUsecase *usecases.TransactionUsecase) *TransactionHandler {
	return &TransactionHandler{
		transactionUsecase: transactionUsecase,
	}
}

// CreateTransaction godoc
// @Summary Create a new transaction
// @Description Create a new sale or purchase transaction
// @Tags transactions
// @Accept json
// @Produce json
// @Param transaction body entities.Transaction true "Transaction data"
// @Success 201 {object} entities.Transaction
// @Failure 400 {object} map[string]string
// @Router /transactions [post]
func (h *TransactionHandler) CreateTransaction(c *gin.Context) {
	var req entities.CreateTransactionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, "Validation Error", "Data yang dikirim tidak valid", map[string]interface{}{"binding": err.Error()})
		return
	}

	transaction, err := h.transactionUsecase.CreateTransactionFromRequest(&req)
	if err != nil {
		response.Error(c, http.StatusBadRequest, "Create Failed", "Gagal membuat transaksi: "+err.Error())
		return
	}

	response.Success(c, http.StatusCreated, transaction)
}

func (h *TransactionHandler) GetAllTransactions(c *gin.Context) {
	page := c.DefaultQuery("page", "1")
	limit := c.DefaultQuery("limit", "10")
	search := c.Query("search")

	transactions, total, err := h.transactionUsecase.GetAllTransactionsWithFilter(page, limit, search)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "Fetch Failed", "Gagal mengambil data transaksi: "+err.Error())
		return
	}

	response.Success(c, http.StatusOK, map[string]interface{}{
		"data":        transactions,
		"total":       total,
		"page":        page,
		"limit":       limit,
		"total_pages": (total + 9) / 10,
	})
}
