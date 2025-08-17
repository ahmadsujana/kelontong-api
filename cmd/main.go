package main

import (
	"api-kelontong/docs"
	"api-kelontong/internal/delivery/http/handlers"
	"api-kelontong/internal/delivery/http/middleware"
	"api-kelontong/internal/delivery/http/routes"
	"api-kelontong/internal/infrastructure/database"
	"api-kelontong/internal/infrastructure/repositories"
	"api-kelontong/internal/usecases"
	"log"
	"os"

	"github.com/joho/godotenv"
)

// @title Kelontong API
// @version 1.0
// @description API untuk sistem pencatatan dan kasir kelontong
// @termsOfService http://swagger.io/terms/

// @contact.name API Support
// @contact.url http://www.swagger.io/support
// @contact.email support@swagger.io

// @license.name Apache 2.0
// @license.url http://www.apache.org/licenses/LICENSE-2.0.html

// @host localhost:8080
// @BasePath /api/v1
func main() {
	// Load environment variables
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found")
	}

	// Initialize database
	db := database.NewConnection()

	// Initialize repositories
	productRepo := repositories.NewProductRepository(db)
	transactionRepo := repositories.NewTransactionRepository(db)
	userRepo := repositories.NewUserRepository(db)
	categoryRepo := repositories.NewCategoryRepository(db)

	// Initialize usecases
	productUsecase := usecases.NewProductUsecase(productRepo)
	transactionUsecase := usecases.NewTransactionUsecase(transactionRepo, productRepo)
	jwtSecret := os.Getenv("JWT_SECRET")
	if jwtSecret == "" {
		jwtSecret = "kelontong-secret-key"
	}
	authUsecase := usecases.NewAuthUsecase(userRepo, jwtSecret)
	userUsecase := usecases.NewUserUsecase(userRepo)
	categoryUsecase := usecases.NewCategoryUsecase(categoryRepo)

	// Initialize handlers
	productHandler := handlers.NewProductHandler(productUsecase)
	transactionHandler := handlers.NewTransactionHandler(transactionUsecase)
	authHandler := handlers.NewAuthHandler(authUsecase)
	userHandler := handlers.NewUserHandler(userUsecase)
	categoryHandler := handlers.NewCategoryHandler(categoryUsecase)

	// Initialize middleware
	authMiddleware := middleware.NewAuthMiddleware(authUsecase, userUsecase)

	// Setup routes
	router := routes.SetupRoutes(productHandler, transactionHandler, authHandler, userHandler, categoryHandler, authMiddleware)

	// Set Swagger info
	docs.SwaggerInfo.Title = "Kelontong API"
	docs.SwaggerInfo.Description = "API untuk sistem pencatatan dan kasir kelontong"
	docs.SwaggerInfo.Version = "1.0"
	docs.SwaggerInfo.Host = "localhost:8080"
	docs.SwaggerInfo.BasePath = "/api/v1"

	// Start server
	port := os.Getenv("SERVER_PORT")
	if port == "" {
		port = "8080"
	}

	log.Printf("Server starting on port %s", port)
	log.Printf("Swagger documentation available at http://localhost:%s/swagger/index.html", port)
	
	if err := router.Run(":" + port); err != nil {
		log.Fatal("Failed to start server:", err)
	}
}