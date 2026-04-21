package database

import (
	"os"
	"testing"
)

func TestConnect(t *testing.T) {
	// Create temp database
	tmpfile := "/tmp/test_logsec.db"
	defer os.Remove(tmpfile)

	config := Config{
		Path:         tmpfile,
		MaxOpenConns: 5,
		MaxIdleConns: 2,
	}

	db, err := Connect(config)
	if err != nil {
		t.Fatalf("Failed to connect: %v", err)
	}
	defer db.Close()

	// Test ping
	if err := db.Ping(); err != nil {
		t.Fatalf("Failed to ping database: %v", err)
	}
}

func TestRunMigrations(t *testing.T) {
	// Create temp database
	tmpfile := "/tmp/test_logsec_migrations.db"
	defer os.Remove(tmpfile)

	config := DefaultConfig()
	config.Path = tmpfile

	db, err := Connect(config)
	if err != nil {
		t.Fatalf("Failed to connect: %v", err)
	}
	defer db.Close()

	// Run migrations
	if err := RunMigrations(db); err != nil {
		t.Fatalf("Failed to run migrations: %v", err)
	}

	// Verify tables exist
	tables := []string{"pages", "blocks", "page_refs", "hashtags", "metadata"}
	for _, table := range tables {
		var name string
		err := db.QueryRow("SELECT name FROM sqlite_master WHERE type='table' AND name=?", table).Scan(&name)
		if err != nil {
			t.Errorf("Table %s does not exist: %v", table, err)
		}
	}

	// Verify schema version
	version, err := GetSchemaVersion(db)
	if err != nil {
		t.Fatalf("Failed to get schema version: %v", err)
	}

	if version != "1" {
		t.Errorf("Expected schema version 1, got %s", version)
	}
}

func TestGetStats(t *testing.T) {
	// Create temp database
	tmpfile := "/tmp/test_logsec_stats.db"
	defer os.Remove(tmpfile)

	config := DefaultConfig()
	config.Path = tmpfile

	db, err := Connect(config)
	if err != nil {
		t.Fatalf("Failed to connect: %v", err)
	}
	defer db.Close()

	// Run migrations
	if err := RunMigrations(db); err != nil {
		t.Fatalf("Failed to run migrations: %v", err)
	}

	// Get stats
	stats, err := GetStats(db)
	if err != nil {
		t.Fatalf("Failed to get stats: %v", err)
	}

	// Verify stats structure
	expectedKeys := []string{
		"total_pages",
		"total_blocks",
		"total_words",
		"total_page_refs",
		"total_hashtags",
		"last_update",
	}

	for _, key := range expectedKeys {
		if _, exists := stats[key]; !exists {
			t.Errorf("Missing stats key: %s", key)
		}
	}

	// Initial stats should be zero
	if stats["total_pages"].(int) != 0 {
		t.Errorf("Expected 0 pages, got %d", stats["total_pages"])
	}
}
