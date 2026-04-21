package main

import (
	"logsec-backend/handlers"
	"logsec-backend/internal/database"
	"log"
	"os"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

func main() {
	// Get configuration from environment
	journalsPath := os.Getenv("JOURNALS_PATH")
	if journalsPath == "" {
		journalsPath = "/data/journals"
	}

	dbPath := os.Getenv("DB_PATH")
	if dbPath == "" {
		dbPath = "./logsec.db"
	}

	// Verify journals path exists
	if _, err := os.Stat(journalsPath); os.IsNotExist(err) {
		log.Fatalf("Journals path does not exist: %s", journalsPath)
	}

	// Connect to database
	log.Println("Connecting to database...")
	dbConfig := database.DefaultConfig()
	dbConfig.Path = dbPath

	db, err := database.Connect(dbConfig)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer db.Close()

	// Run migrations
	if err := database.RunMigrations(db); err != nil {
		log.Fatalf("Failed to run migrations: %v", err)
	}

	version, err := database.GetSchemaVersion(db)
	if err != nil {
		log.Fatalf("Failed to get schema version: %v", err)
	}
	log.Printf("Database schema version: %s", version)

	// Initialize cache manager
	cache := database.NewCacheManager()

	// Load all blocks into cache
	log.Println("Loading blocks into cache...")
	if err := cache.LoadFromDatabase(db); err != nil {
		log.Fatalf("Failed to load cache: %v", err)
	}
	log.Printf("Loaded %d blocks into cache", cache.Size())

	// Set Gin to release mode in production
	if os.Getenv("GIN_MODE") == "release" {
		gin.SetMode(gin.ReleaseMode)
	}

	// Create router
	router := gin.Default()

	// Configure CORS
	corsConfig := cors.DefaultConfig()
	corsConfig.AllowOrigins = []string{"http://localhost:4321", "http://localhost:3000"}
	corsConfig.AllowMethods = []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"}
	corsConfig.AllowHeaders = []string{"Origin", "Content-Type", "Accept"}
	router.Use(cors.New(corsConfig))

	// Create handlers
	journalsHandler := handlers.NewJournalsHandler(journalsPath)
	dbHandler := handlers.NewDatabaseHandler(db, cache)

	// API routes
	api := router.Group("/api")
	{
		// Health check
		api.GET("/health", journalsHandler.HealthCheck)

		// Database-backed endpoints (NEW - hierarchical blocks)
		api.GET("/v2/journals", dbHandler.GetAllJournals)
		api.GET("/v2/journals/:date", dbHandler.GetJournalByDate)
		api.PUT("/v2/journals/:date", dbHandler.SaveJournal)
		api.GET("/v2/blocks/:uuid", dbHandler.GetBlock)
		api.GET("/v2/blocks", dbHandler.SearchBlocks)
		api.GET("/v2/stats", dbHandler.GetStats)

		// Legacy file-based endpoints (for backward compatibility)
		api.GET("/journals", journalsHandler.GetAllJournals)
		api.GET("/journals/:date", journalsHandler.GetJournalByDate)
		api.GET("/stats", journalsHandler.GetStats)
		api.GET("/heatmap", journalsHandler.GetActivityHeatmap)
	}

	// Start server
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	log.Printf("Starting LogSec backend server on port %s", port)
	log.Printf("Journals path: %s", journalsPath)
	log.Printf("Database path: %s", dbPath)

	if err := router.Run(":" + port); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}
