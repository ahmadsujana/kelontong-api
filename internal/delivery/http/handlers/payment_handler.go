package handlers

import (
	"api-kelontong/internal/domain/entities"
	"api-kelontong/internal/usecases"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

type PaymentHandler struct {
	paymentUsecase *usecases.PaymentUsecase
}

func NewPaymentHandler(paymentUsecase *usecases.PaymentUsecase) *PaymentHandler {
	return &PaymentHandler{
		paymentUsecase: paymentUsecase,
	}
}

// CreatePayment godoc
// @Summary Create payment
// @Description Create payment for a transaction (Cashier+)
// @Tags payments
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param payment body entities.CreatePaymentRequest true "Payment data"
// @Success 201 {object} entities.Payment
// @Failure 400 {object} map[string]string
// @Router /payments [post]
func (h *PaymentHandler) CreatePayment(c *gin.Context) {
	var req entities.CreatePaymentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	userID, _ := c.Get("user_id")
	createdBy := userID.(uint)

	payment, err := h.paymentUsecase.CreatePayment(&req, createdBy)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, payment)
}

// GetAllPayments godoc
// @Summary Get all payments
// @Description Get list of all payments (Manager+)
// @Tags payments
// @Accept json
// @Produce json
// @Security BearerAuth
// @Success 200 {array} entities.Payment
// @Router /payments [get]
func (h *PaymentHandler) GetAllPayments(c *gin.Context) {
	payments, err := h.paymentUsecase.GetAllPayments()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, payments)
}

// GetPaymentsByTransaction godoc
// @Summary Get payments by transaction
// @Description Get all payments for a specific transaction (Cashier+)
// @Tags payments
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param transaction_id path int true "Transaction ID"
// @Success 200 {array} entities.Payment
// @Router /payments/transaction/{transaction_id} [get]
func (h *PaymentHandler) GetPaymentsByTransaction(c *gin.Context) {
	transactionID, err := strconv.ParseUint(c.Param("transaction_id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid transaction ID"})
		return
	}

	payments, err := h.paymentUsecase.GetPaymentsByTransaction(uint(transactionID))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, payments)
}