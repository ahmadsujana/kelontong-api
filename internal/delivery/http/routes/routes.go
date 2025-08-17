package routes

import (
	"api-kelontong/internal/delivery/http/handlers"
	"api-kelontong/internal/delivery/http/middleware"
	"api-kelontong/internal/domain/entities"
	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
	"time"
)

func SetupRoutes(
	productHandler *handlers.ProductHandler,
	transactionHandler *handlers.TransactionHandler,
	authHandler *handlers.AuthHandler,
	userHandler *handlers.UserHandler,
	categoryHandler *handlers.CategoryHandler,
	authMiddleware *middleware.AuthMiddleware,
) *gin.Engine {
	r := gin.Default()

	// CORS middleware
	r.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"http://localhost:3000"},
		AllowMethods:     []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Authorization"},
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: true,
		MaxAge:           12 * time.Hour,
	}))

	// Swagger documentation
	r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	// API routes
	api := r.Group("/api/v1")
	{
		// Auth routes (public)
		auth := api.Group("/auth")
		{
			auth.POST("/login", authHandler.Login)
		}

		// Protected routes
		protected := api.Group("/")
		protected.Use(authMiddleware.RequireAuth())
		{
			// Product routes (Cashier+)
			protected.GET("/products", productHandler.GetAllProducts)
			protected.GET("/products/:barcode", productHandler.GetProductByBarcode)
			protected.POST("/products", authMiddleware.RequireRole(entities.RoleManager), productHandler.CreateProduct)
			protected.PUT("/products/:id", authMiddleware.RequireRole(entities.RoleManager), productHandler.UpdateProduct)
			protected.DELETE("/products/:id", authMiddleware.RequireRole(entities.RoleManager), productHandler.DeleteProduct)

			// Category routes (Cashier+)
			protected.GET("/categories", categoryHandler.GetAllCategories)
			protected.GET("/categories/names", productHandler.GetProductCategories)

			// Transaction routes (Cashier+)
			protected.GET("/transactions", transactionHandler.GetAllTransactions)
			protected.POST("/transactions", transactionHandler.CreateTransaction)

			// Auth profile (Authenticated users)
			protected.GET("/auth/profile", authHandler.GetProfile)

			// User management routes (Admin only)
			users := protected.Group("/users")
			users.Use(authMiddleware.RequireRole(entities.RoleAdmin))
			{
				users.POST("", userHandler.CreateUser)
				users.GET("", userHandler.GetAllUsers)
				users.GET("/:id", userHandler.GetUserByID)
				users.PUT("/:id", userHandler.UpdateUser)
				users.DELETE("/:id", userHandler.DeleteUser)
			}
		}
	}

	return r
}