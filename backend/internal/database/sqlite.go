package database

import (
	"database/sql"
	"embed"
	"fmt"
	"os"
	"path/filepath"
	"time"

	_ "github.com/mattn/go-sqlite3"
)

//go:embed migrations/*.sql
var migrationsFS embed.FS

// Config holds database configuration
type Config struct {
	Path            string
	MaxOpenConns    int
	MaxIdleConns    int
	ConnMaxLifetime time.Duration
}

// DefaultConfig returns default database configuration
func DefaultConfig() Config {
	return Config{
		Path:            "./logsec.db",
		MaxOpenConns:    25,
		MaxIdleConns:    5,
		ConnMaxLifetime: 5 * time.Minute,
	}
}

// Connect establishes a connection to the SQLite database
func Connect(config Config) (*sql.DB, error) {
	// Ensure directory exists
	dir := filepath.Dir(config.Path)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return nil, fmt.Errorf("failed to create database directory: %w", err)
	}

	// Connection string with optimizations
	// - WAL mode for better concurrency
	// - NORMAL synchronous for balance of safety and speed
	// - 10s busy timeout for write conflicts
	dsn := fmt.Sprintf("%s?_journal_mode=WAL&_synchronous=NORMAL&_busy_timeout=10000&_foreign_keys=ON", config.Path)

	db, err := sql.Open("sqlite3", dsn)
	if err != nil {
		return nil, fmt.Errorf("failed to open database: %w", err)
	}

	// Configure connection pool
	db.SetMaxOpenConns(config.MaxOpenConns)
	db.SetMaxIdleConns(config.MaxIdleConns)
	db.SetConnMaxLifetime(config.ConnMaxLifetime)

	// Test connection
	if err := db.Ping(); err != nil {
		return nil, fmt.Errorf("failed to ping database: %w", err)
	}

	return db, nil
}

// RunMigrations executes all SQL migrations
func RunMigrations(db *sql.DB) error {
	// Read and execute migration file
	migrationSQL, err := migrationsFS.ReadFile("migrations/001_init.sql")
	if err != nil {
		return fmt.Errorf("failed to read migration file: %w", err)
	}

	// Execute migration in a transaction
	tx, err := db.Begin()
	if err != nil {
		return fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer tx.Rollback()

	if _, err := tx.Exec(string(migrationSQL)); err != nil {
		return fmt.Errorf("failed to execute migration: %w", err)
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("failed to commit migration: %w", err)
	}

	return nil
}

// GetSchemaVersion returns the current schema version
func GetSchemaVersion(db *sql.DB) (string, error) {
	var version string
	err := db.QueryRow("SELECT value FROM metadata WHERE key = 'schema_version'").Scan(&version)
	if err != nil {
		return "", fmt.Errorf("failed to get schema version: %w", err)
	}
	return version, nil
}

// GetStats returns database statistics
func GetStats(db *sql.DB) (map[string]interface{}, error) {
	var stats struct {
		TotalPages    int
		TotalBlocks   int
		TotalWords    int
		TotalPageRefs int
		TotalHashtags int
		LastUpdate    int64
	}

	query := `
		SELECT
			total_pages,
			total_blocks,
			total_words,
			total_page_refs,
			total_hashtags,
			last_update
		FROM stats_summary
	`

	err := db.QueryRow(query).Scan(
		&stats.TotalPages,
		&stats.TotalBlocks,
		&stats.TotalWords,
		&stats.TotalPageRefs,
		&stats.TotalHashtags,
		&stats.LastUpdate,
	)

	if err != nil {
		return nil, fmt.Errorf("failed to get stats: %w", err)
	}

	return map[string]interface{}{
		"total_pages":     stats.TotalPages,
		"total_blocks":    stats.TotalBlocks,
		"total_words":     stats.TotalWords,
		"total_page_refs": stats.TotalPageRefs,
		"total_hashtags":  stats.TotalHashtags,
		"last_update":     stats.LastUpdate,
	}, nil
}
