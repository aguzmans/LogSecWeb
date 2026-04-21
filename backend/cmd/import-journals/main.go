package main

import (
	"context"
	"log"
	"os"
	"time"

	"logsec-backend/internal/database"
	"logsec-backend/internal/importer"
	"logsec-backend/internal/queue"
)

func main() {
	log.Println("LogSec Dashboard - Journal Importer")
	log.Println("===================================")

	// Get configuration from environment
	journalsPath := os.Getenv("JOURNALS_PATH")
	if journalsPath == "" {
		journalsPath = "/Users/abel/Documents/LogSec/journals/journals"
	}

	dbPath := os.Getenv("DB_PATH")
	if dbPath == "" {
		dbPath = "./logsec.db"
	}

	log.Printf("Journals path: %s\n", journalsPath)
	log.Printf("Database path: %s\n", dbPath)
	log.Println()

	// Connect to database
	log.Println("Connecting to database...")
	config := database.DefaultConfig()
	config.Path = dbPath

	db, err := database.Connect(config)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer db.Close()

	log.Println("✓ Connected successfully")

	// Run migrations if needed
	log.Println("Checking schema...")
	if err := database.RunMigrations(db); err != nil {
		log.Fatalf("Failed to run migrations: %v", err)
	}

	version, err := database.GetSchemaVersion(db)
	if err != nil {
		log.Fatalf("Failed to get schema version: %v", err)
	}

	log.Printf("✓ Schema version: %s\n", version)
	log.Println()

	// Create cache manager
	cache := database.NewCacheManager()
	log.Println("✓ Cache manager initialized")

	// Create write queue
	writeQueue := queue.NewWriteQueue(db, 1000)
	defer writeQueue.Close()
	log.Println("✓ Write queue initialized")
	log.Println()

	// Create importer
	ji := importer.NewJournalImporter(db, writeQueue, cache, journalsPath)

	// Import all journals
	start := time.Now()
	ctx := context.Background()

	if err := ji.ImportAll(ctx); err != nil {
		log.Fatalf("Import failed: %v", err)
	}

	duration := time.Since(start)

	// Get statistics
	log.Println()
	log.Println("Import Statistics:")
	log.Println("==================")

	stats, err := ji.GetImportStats()
	if err != nil {
		log.Fatalf("Failed to get stats: %v", err)
	}

	for key, value := range stats {
		log.Printf("%-20s: %v\n", key, value)
	}

	log.Println()
	log.Printf("Import duration: %s\n", duration)
	log.Println()

	// Cache statistics
	cacheStats := cache.GetStats()
	log.Println("Cache Statistics:")
	log.Println("=================")
	log.Printf("Total blocks cached: %d\n", cache.Size())
	log.Printf("Cache hits: %d\n", cacheStats.Hits)
	log.Printf("Cache misses: %d\n", cacheStats.Misses)
	log.Printf("Hit rate: %.2f%%\n", cache.HitRate())

	log.Println()

	// Write queue metrics
	queueMetrics := writeQueue.GetMetrics()
	log.Println("Write Queue Metrics:")
	log.Println("====================")
	log.Printf("Total operations: %d\n", queueMetrics.TotalOperations)
	log.Printf("Successful writes: %d\n", queueMetrics.SuccessfulWrites)
	log.Printf("Failed writes: %d\n", queueMetrics.FailedWrites)
	log.Printf("Average latency: %dms\n", queueMetrics.AverageLatency.Milliseconds())

	log.Println()
	log.Println("✅ Import completed successfully!")
	log.Println()
	log.Println("Next steps:")
	log.Println("  1. Start the API server: go run main.go")
	log.Println("  2. Access the dashboard at http://localhost:4321")
}
