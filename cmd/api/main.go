package main

import (
	"log"
	"vending-machine-backend/internal/config"
	"vending-machine-backend/internal/database"
	"vending-machine-backend/internal/handlers"
	"vending-machine-backend/internal/middleware"
	"vending-machine-backend/internal/repositories"
	"vending-machine-backend/internal/services"

	"github.com/gin-gonic/gin"
)

func main() {
	cfg, err := config.LoadConfig()
	if err != nil {
		log.Fatal("Failed to load config:", err)
	}

	db, err := database.Connect(cfg.Database)
	if err != nil {
		log.Fatal("Failed to connect to database:", err)
	}

	if err := database.RunMigrations(db); err != nil {
		log.Fatal("Failed to run migrations:", err)
	}

	// Seed data
	if err := database.SeedData(db); err != nil {
		log.Fatal("Failed to seed data:", err)
	}

	// Initialize repositories
	productRepo := repositories.NewProductRepository(db)
	moneyRepo := repositories.NewMoneyRepository(db)
	transactionRepo := repositories.NewTransactionRepository(db)

	// Initialize services
	changeCalculator := services.NewChangeCalculator()
	productService := services.NewProductService(productRepo)
	transactionService := services.NewTransactionService(transactionRepo, productRepo, moneyRepo, changeCalculator)

	// Initialize handlers
	productHandler := handlers.NewProductHandler(productService)
	transactionHandler := handlers.NewTransactionHandler(transactionService)
	adminProductHandler := handlers.NewAdminProductHandler(productService)
	adminMoneyHandler := handlers.NewAdminMoneyHandler(moneyRepo)
	adminTransactionHandler := handlers.NewAdminTransactionHandler(transactionRepo)

	// Setup router
	router := gin.Default()

	// Middleware
	router.Use(middleware.Logger())
	router.Use(middleware.CORS(cfg.CORS))
	router.Use(middleware.ErrorHandler())

	// Health check
	router.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "ok"})
	})

	// Customer APIs
	v1 := router.Group("/api/v1")
	{
		// Product APIs
		v1.GET("/products", productHandler.GetProducts)

		// Money APIs
		v1.GET("/money/status", transactionHandler.GetMoneyStatus)

		// Transaction APIs
		v1.POST("/transactions/validate", transactionHandler.ValidatePurchase)
		v1.POST("/transactions/purchase", transactionHandler.Purchase)
	}

	// Admin APIs
	admin := v1.Group("/admin")
	{
		// Product Management
		admin.GET("/products", adminProductHandler.GetProducts)
		admin.POST("/products", adminProductHandler.CreateProduct)
		admin.GET("/products/:id", adminProductHandler.GetProduct)
		admin.PUT("/products/:id", adminProductHandler.UpdateProduct)
		admin.DELETE("/products/:id", adminProductHandler.DeleteProduct)

		// Money Stock Management
		admin.GET("/money", adminMoneyHandler.GetMoneyStocks)
		admin.PUT("/money/:id", adminMoneyHandler.UpdateMoneyStock)
		admin.POST("/money/refill", adminMoneyHandler.RefillMoneyStocks)

		// Transaction History
		admin.GET("/transactions", adminTransactionHandler.GetTransactions)
		admin.GET("/transactions/:id", adminTransactionHandler.GetTransaction)
	}

	log.Printf("Server starting on port %s", cfg.Server.Port)
	if err := router.Run(":" + cfg.Server.Port); err != nil {
		log.Fatal("Failed to start server:", err)
	}
}
