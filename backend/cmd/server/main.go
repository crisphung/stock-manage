package main

import (
	"log"
	"net/http"
	"os"

	"stock-backend/internal/config"
	"stock-backend/internal/handlers"
	"stock-backend/internal/repository"
	"stock-backend/internal/services"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

func main() {
	// Load environment variables
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found, using system environment variables")
	}

	// Get configuration from environment
	useMongoStr := os.Getenv("USE_MONGODB")
	useMongo := useMongoStr == "true"

	useMarketStackStr := os.Getenv("USE_MARKETSTACK_API")
	useMarketStack := useMarketStackStr == "true"

	marketStackAPIKey := os.Getenv("MARKETSTACK_API_KEY")

	var stockRepo repository.StockRepository

	// Initialize repository based on configuration
	if useMongo {
		// MongoDB configuration
		mongoURI := os.Getenv("MONGO_URI")
		if mongoURI == "" {
			mongoURI = "mongodb://localhost:27017"
		}
		mongoDatabase := os.Getenv("MONGO_DATABASE")
		if mongoDatabase == "" {
			mongoDatabase = "stock_db"
		}

		// Connect to MongoDB
		db, err := config.ConnectMongoDB(config.MongoConfig{
			URI:      mongoURI,
			Database: mongoDatabase,
		})
		if err != nil {
			log.Fatal("Failed to connect to MongoDB:", err)
		}

		// Create MongoDB repository
		mongoRepo := repository.NewMongoStockRepository(db)

		// Create indexes
		if err := mongoRepo.CreateIndexes(); err != nil {
			log.Printf("Warning: Failed to create indexes: %v", err)
		}

		stockRepo = mongoRepo
		log.Println("Using MongoDB repository")
	} else {
		// Use mock repository for development
		stockRepo = repository.NewMockStockRepository()
		log.Println("Using mock repository")
	}

	// Initialize service
	var stockService services.StockServiceInterface

	if useMarketStack && marketStackAPIKey != "" {
		log.Println("Using MarketStack API with MongoDB fallback")
		stockService = services.NewMarketStackStockService(stockRepo, marketStackAPIKey, true)
	} else {
		if useMarketStack && marketStackAPIKey == "" {
			log.Println("Warning: USE_MARKETSTACK_API is true but MARKETSTACK_API_KEY is not set")
		}
		log.Println("Using repository data only")
		stockService = services.NewStockService(stockRepo)
	}

	// Initialize handlers
	stockHandler := handlers.NewStockHandler(stockService)

	// Setup router
	router := gin.Default()

	// CORS configuration
	config := cors.DefaultConfig()
	config.AllowOrigins = []string{"http://localhost:3000", "http://localhost:5173"}
	config.AllowMethods = []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"}
	config.AllowHeaders = []string{"Origin", "Content-Type", "Accept"}
	router.Use(cors.New(config))

	// API routes
	api := router.Group("/api")
	{
		// Stock routes
		api.GET("/stocks/search", stockHandler.SearchStocks)
		api.GET("/stocks/:symbol", stockHandler.GetStockDetail)
		api.GET("/stocks/:symbol/history", stockHandler.GetStockHistory)

		// Company routes
		api.GET("/companies/:symbol", stockHandler.GetCompanyInfo)

		// Sector routes
		api.GET("/sectors", stockHandler.GetSectors)
		api.GET("/sectors/:sector/stocks", stockHandler.GetStocksBySector)

		// Health check
		api.GET("/health", func(c *gin.Context) {
			dataSource := "mongodb"
			if !useMongo {
				dataSource = "mock"
			}
			if useMarketStack && marketStackAPIKey != "" {
				dataSource = "marketstack-api+mongodb"
			}

			c.JSON(http.StatusOK, gin.H{
				"status":     "ok",
				"dataSource": dataSource,
			})
		})
	}

	// Start server
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	log.Printf("Server starting on port %s...", port)
	if err := router.Run(":" + port); err != nil {
		log.Fatal("Failed to start server:", err)
	}
}
