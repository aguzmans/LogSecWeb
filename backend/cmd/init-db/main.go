package main

import (
	"log"
	"os"

	"logsec-backend/internal/database"
)

func main() {
	log.Println("LogSec Dashboard - Database Initialization")

	// Get database path from environment or use default
	dbPath := os.Getenv("DB_PATH")
	if dbPath == "" {
		dbPath = "./logsec.db"
	}

	log.Printf("Database path: %s\n", dbPath)

	// Create database configuration
	config := database.Config{
		Path:            dbPath,
		MaxOpenConns:    25,
		MaxIdleConns:    5,
	}

	// Connect to database
	log.Println("Connecting to database...")
	db, err := database.Connect(config)
	if err != nil {
		log.Fatalf("Failed to connect to database: %v", err)
	}
	defer db.Close()

	log.Println("✓ Connected successfully")

	// Run migrations
	log.Println("Running migrations...")
	if err := database.RunMigrations(db); err != nil {
		log.Fatalf("Failed to run migrations: %v", err)
	}

	log.Println("✓ Migrations completed")

	// Verify schema version
	version, err := database.GetSchemaVersion(db)
	if err != nil {
		log.Fatalf("Failed to get schema version: %v", err)
	}

	log.Printf("✓ Schema version: %s\n", version)

	// Get initial stats
	stats, err := database.GetStats(db)
	if err != nil {
		log.Fatalf("Failed to get stats: %v", err)
	}

	log.Println("\n" + "Database Statistics:")
	log.Println("=" + string(make([]byte, 50)))
	for key, value := range stats {
		log.Printf("%-20s: %v\n", key, value)
	}

	log.Println("\n" + "✅ Database initialized successfully!")
	log.Println("\nNext steps:")
	log.Println("  1. Run the parser to import journal files")
	log.Println("  2. Start the API server")
	log.Println("  3. Access the dashboard at http://localhost:4321")
}
