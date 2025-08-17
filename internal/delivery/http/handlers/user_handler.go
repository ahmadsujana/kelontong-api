package handlers

import (
	"api-kelontong/internal/delivery/http/response"
	"api-kelontong/internal/domain/entities"
	"api-kelontong/internal/usecases"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

type UserHandler struct {
	userUsecase *usecases.UserUsecase
}

func NewUserHandler(userUsecase *usecases.UserUsecase) *UserHandler {
	return &UserHandler{
		userUsecase: userUsecase,
	}
}

// CreateUser godoc
// @Summary Create a new user
// @Description Create a new user (Admin only)
// @Tags users
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param user body entities.CreateUserRequest true "User data"
// @Success 201 {object} entities.User
// @Failure 400 {object} map[string]string
// @Failure 403 {object} map[string]string
// @Router /users [post]
func (h *UserHandler) CreateUser(c *gin.Context) {
	var req entities.CreateUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.Error(c, http.StatusBadRequest, "Validation Error", "Data yang dikirim tidak valid", map[string]interface{}{"binding": err.Error()})
		return
	}

	user, err := h.userUsecase.CreateUser(&req)
	if err != nil {
		response.Error(c, http.StatusBadRequest, "Create Failed", "Gagal membuat pengguna: "+err.Error())
		return
	}

	response.Success(c, http.StatusCreated, user)
}

// GetAllUsers godoc
// @Summary Get all users
// @Description Get list of all users (Admin/Manager only)
// @Tags users
// @Accept json
// @Produce json
// @Security BearerAuth
// @Success 200 {array} entities.User
// @Failure 403 {object} map[string]string
// @Router /users [get]
func (h *UserHandler) GetAllUsers(c *gin.Context) {
	page := c.DefaultQuery("page", "1")
	limit := c.DefaultQuery("limit", "10")
	search := c.Query("search")

	users, total, err := h.userUsecase.GetAllUsersWithFilter(page, limit, search)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "Fetch Failed", "Gagal mengambil data pengguna: "+err.Error())
		return
	}

	response.Success(c, http.StatusOK, map[string]interface{}{
		"data":        users,
		"total":       total,
		"page":        page,
		"limit":       limit,
		"total_pages": (total + 9) / 10, // Calculate total pages
	})
}

// GetUserByID godoc
// @Summary Get user by ID
// @Description Get user details by ID (Admin/Manager only)
// @Tags users
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path int true "User ID"
// @Success 200 {object} entities.User
// @Failure 404 {object} map[string]string
// @Router /users/{id} [get]
func (h *UserHandler) GetUserByID(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid user ID"})
		return
	}

	user, err := h.userUsecase.GetUserByID(uint(id))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "User not found"})
		return
	}

	c.JSON(http.StatusOK, user)
}

// UpdateUser godoc
// @Summary Update user
// @Description Update user details (Admin only)
// @Tags users
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path int true "User ID"
// @Param updates body map[string]interface{} true "Update data"
// @Success 200 {object} entities.User
// @Failure 400 {object} map[string]string
// @Router /users/{id} [put]
func (h *UserHandler) UpdateUser(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		response.Error(c, http.StatusBadRequest, "Invalid ID", "ID pengguna tidak valid")
		return
	}

	var updates map[string]interface{}
	if err := c.ShouldBindJSON(&updates); err != nil {
		response.Error(c, http.StatusBadRequest, "Validation Error", "Data yang dikirim tidak valid", map[string]interface{}{"binding": err.Error()})
		return
	}

	user, err := h.userUsecase.UpdateUser(uint(id), updates)
	if err != nil {
		response.Error(c, http.StatusBadRequest, "Update Failed", "Gagal memperbarui pengguna: "+err.Error())
		return
	}

	response.Success(c, http.StatusOK, user)
}

// DeleteUser godoc
// @Summary Delete user
// @Description Delete user (Admin only)
// @Tags users
// @Accept json
// @Produce json
// @Security BearerAuth
// @Param id path int true "User ID"
// @Success 200 {object} map[string]string
// @Failure 400 {object} map[string]string
// @Router /users/{id} [delete]
func (h *UserHandler) DeleteUser(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		response.Error(c, http.StatusBadRequest, "Invalid ID", "ID pengguna tidak valid")
		return
	}

	if err := h.userUsecase.DeleteUser(uint(id)); err != nil {
		response.Error(c, http.StatusBadRequest, "Delete Failed", "Gagal menghapus pengguna: "+err.Error())
		return
	}

	response.Success(c, http.StatusOK, map[string]string{"message": "Pengguna berhasil dihapus"})
}