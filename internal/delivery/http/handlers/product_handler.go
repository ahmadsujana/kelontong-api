package handlers

import (
	"api-kelontong/internal/delivery/http/response"
	"api-kelontong/internal/domain/entities"
	"api-kelontong/internal/usecases"
	"net/http"

	"github.com/gin-gonic/gin"
)

type ProductHandler struct {
	productUsecase *usecases.ProductUsecase
}

func NewProductHandler(productUsecase *usecases.ProductUsecase) *ProductHandler {
	return &ProductHandler{
		productUsecase: productUsecase,
	}
}

// CreateProduct godoc
// @Summary Create a new product
// @Description Create a new product with the input payload
// @Tags products
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param product body entities.Product true "Product data"
// @Success 201 {object} response.SuccessResponse
// @Failure 400 {object} response.ErrorResponse
// @Router /products [post]
func (h *ProductHandler) CreateProduct(c *gin.Context) {
	var product entities.Product
	if err := c.ShouldBindJSON(&product); err != nil {
		response.Error(c, http.StatusBadRequest, "Validation Error", "Data yang dikirim tidak valid", map[string]interface{}{"binding": err.Error()})
		return
	}

	if err := h.productUsecase.CreateProduct(&product); err != nil {
		response.Error(c, http.StatusBadRequest, "Create Failed", "Gagal membuat produk: "+err.Error())
		return
	}

	response.Success(c, http.StatusCreated, product)
}

// GetProductByBarcode godoc
// @Summary Get product by barcode
// @Description Get product details by barcode
// @Tags products
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param barcode path string true "Product barcode"
// @Success 200 {object} entities.Product
// @Failure 404 {object} response.ErrorResponse
// @Router /products/{barcode} [get]
func (h *ProductHandler) GetProductByBarcode(c *gin.Context) {
	barcode := c.Param("barcode")
	
	product, err := h.productUsecase.GetProductByBarcode(barcode)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Product not found"})
		return
	}

	c.JSON(http.StatusOK, product)
}

// GetAllProducts godoc
// @Summary Get all products
// @Description Get list of all products with pagination, search, and filter
// @Tags products
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param page query int false "Page number" default(1)
// @Param limit query int false "Items per page" default(10)
// @Param search query string false "Search term"
// @Param category query string false "Category filter"
// @Success 200 {object} response.SuccessResponse
// @Router /products [get]
func (h *ProductHandler) GetAllProducts(c *gin.Context) {
	filter := entities.ProductFilter{
		Page:     c.DefaultQuery("page", "1"),
		Limit:    c.DefaultQuery("limit", "10"),
		Search:   c.Query("search"),
		Category: c.Query("category"),
	}

	productResponse, err := h.productUsecase.GetAllProductsWithFilter(filter)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "Fetch Failed", "Gagal mengambil data produk: "+err.Error())
		return
	}

	response.Success(c, http.StatusOK, productResponse)
}

// GetStockReport godoc
// @Summary Get stock report
// @Description Get stock status of all products
// @Tags stocks
// @Accept json
// @Produce json
// @Success 200 {array} entities.StockReport
// @Router /stocks [get]
func (h *ProductHandler) GetStockReport(c *gin.Context) {
	reports, err := h.productUsecase.GetStockReport()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, reports)
}

// AdjustStock godoc
// @Summary Adjust product stock
// @Description Adjust product stock quantity (Manager+)
// @Tags products
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param adjustment body entities.StockAdjustmentRequest true "Stock adjustment data"
// @Success 200 {object} map[string]string
// @Failure 400 {object} map[string]string
// @Router /products/adjust-stock [post]
func (h *ProductHandler) AdjustStock(c *gin.Context) {
	var req entities.StockAdjustmentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if err := h.productUsecase.AdjustStock(req.ProductID, req.Quantity, req.Notes); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Stock adjusted successfully"})
}

// GetProductCategories godoc
// @Summary Get unique product categories
// @Description Get list of unique categories from products
// @Tags categories
// @Accept json
// @Produce json
// @Success 200 {array} string
// @Router /categories [get]
func (h *ProductHandler) GetProductCategories(c *gin.Context) {
	categories, err := h.productUsecase.GetProductCategories()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, categories)
}

// UpdateProduct godoc
// @Summary Update product
// @Description Update product details (Manager+)
// @Tags products
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path int true "Product ID"
// @Param product body entities.Product true "Product data"
// @Success 200 {object} response.SuccessResponse
// @Failure 400 {object} response.ErrorResponse
// @Router /products/{id} [put]
func (h *ProductHandler) UpdateProduct(c *gin.Context) {
	id := c.Param("id")
	var product entities.Product
	if err := c.ShouldBindJSON(&product); err != nil {
		response.Error(c, http.StatusBadRequest, "Validation Error", "Data yang dikirim tidak valid", map[string]interface{}{"binding": err.Error()})
		return
	}

	if err := h.productUsecase.UpdateProductByID(id, &product); err != nil {
		response.Error(c, http.StatusBadRequest, "Update Failed", "Gagal memperbarui produk: "+err.Error())
		return
	}

	response.Success(c, http.StatusOK, product)
}

// DeleteProduct godoc
// @Summary Delete product
// @Description Delete product (Manager+)
// @Tags products
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path int true "Product ID"
// @Success 200 {object} response.SuccessResponse
// @Failure 400 {object} response.ErrorResponse
// @Router /products/{id} [delete]
func (h *ProductHandler) DeleteProduct(c *gin.Context) {
	id := c.Param("id")
	if err := h.productUsecase.DeleteProductByID(id); err != nil {
		response.Error(c, http.StatusBadRequest, "Delete Failed", "Gagal menghapus produk: "+err.Error())
		return
	}

	response.Success(c, http.StatusOK, map[string]string{"message": "Produk berhasil dihapus"})
}

func (h *ProductHandler) AddStockByBarcode(c *gin.Context) {
	var req struct {
		Barcode  string `json:"barcode" binding:"required"`
		Quantity int    `json:"quantity" binding:"required,min=1"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, "Validation Error", "Data yang dikirim tidak valid", map[string]interface{}{"binding": err.Error()})
		return
	}

	product, err := h.productUsecase.AddStockByBarcode(req.Barcode, req.Quantity)
	if err != nil {
		response.Error(c, http.StatusBadRequest, "Add Stock Failed", err.Error())
		return
	}

	response.Success(c, http.StatusOK, product)
}