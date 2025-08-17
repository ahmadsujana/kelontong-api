package middleware

import (
	"api-kelontong/internal/domain/entities"
	"api-kelontong/internal/usecases"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
)

type AuthMiddleware struct {
	authUsecase *usecases.AuthUsecase
	userUsecase *usecases.UserUsecase
}

func NewAuthMiddleware(authUsecase *usecases.AuthUsecase, userUsecase *usecases.UserUsecase) *AuthMiddleware {
	return &AuthMiddleware{
		authUsecase: authUsecase,
		userUsecase: userUsecase,
	}
}

func (m *AuthMiddleware) RequireAuth() gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Authorization header required"})
			c.Abort()
			return
		}

		tokenString := strings.Replace(authHeader, "Bearer ", "", 1)
		claims, err := m.authUsecase.ValidateToken(tokenString)
		if err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid token"})
			c.Abort()
			return
		}

		// Set user info in context
		c.Set("user_id", uint((*claims)["user_id"].(float64)))
		c.Set("username", (*claims)["username"].(string))
		c.Set("role", entities.Role((*claims)["role"].(string)))
		c.Next()
	}
}

func (m *AuthMiddleware) RequireRole(requiredRole entities.Role) gin.HandlerFunc {
	return func(c *gin.Context) {
		userRole, exists := c.Get("role")
		if !exists {
			c.JSON(http.StatusForbidden, gin.H{"error": "Access denied"})
			c.Abort()
			return
		}

		if !m.userUsecase.HasPermission(userRole.(entities.Role), requiredRole) {
			c.JSON(http.StatusForbidden, gin.H{"error": "Insufficient permissions"})
			c.Abort()
			return
		}

		c.Next()
	}
}