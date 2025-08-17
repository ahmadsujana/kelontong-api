package handlers

import (
	"api-kelontong/internal/domain/entities"
	"api-kelontong/internal/usecases"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

type CartHandler struct {
	cartUsecase *usecases.CartUsecase
}

func NewCartHandler(cartUsecase *usecases.CartUsecase) *CartHandler {
	return &CartHandler{
		cartUsecase: cartUsecase,
	}
}

// AddToCart godoc
// @Summary Add product to cart by barcode
// @Description Add product to cart by scanning barcode (Cashier+)
// @Tags cart
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param item body entities.AddToCartRequest true "Add to cart data"
// @Success 200 {object} map[string]string
// @Failure 400 {object} map[string]string
// @Router /cart/add [post]
func (h *CartHandler) AddToCart(c *gin.Context) {
	var req entities.AddToCartRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	userID, _ := c.Get("user_id")
	if err := h.cartUsecase.AddToCart(userID.(uint), &req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Product added to cart successfully"})
}

// GetCart godoc
// @Summary Get user cart
// @Description Get current user's cart with items (Cashier+)
// @Tags cart
// @Accept json
// @Produce json
// @Security BearerAuth
// @Success 200 {object} entities.Cart
// @Router /cart [get]
func (h *CartHandler) GetCart(c *gin.Context) {
	userID, _ := c.Get("user_id")
	cart, err := h.cartUsecase.GetCart(userID.(uint))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, cart)
}

// RemoveFromCart godoc
// @Summary Remove product from cart
// @Description Remove product from cart (Cashier+)
// @Tags cart
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param product_id path int true "Product ID"
// @Success 200 {object} map[string]string
// @Router /cart/remove/{product_id} [delete]
func (h *CartHandler) RemoveFromCart(c *gin.Context) {
	productID, err := strconv.ParseUint(c.Param("product_id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid product ID"})
		return
	}

	userID, _ := c.Get("user_id")
	if err := h.cartUsecase.RemoveFromCart(userID.(uint), uint(productID)); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Product removed from cart"})
}

// ClearCart godoc
// @Summary Clear cart
// @Description Clear all items from cart (Cashier+)
// @Tags cart
// @Accept json
// @Produce json
// @Security BearerAuth
// @Success 200 {object} map[string]string
// @Router /cart/clear [delete]
func (h *CartHandler) ClearCart(c *gin.Context) {
	userID, _ := c.Get("user_id")
	if err := h.cartUsecase.ClearCart(userID.(uint)); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Cart cleared successfully"})
}