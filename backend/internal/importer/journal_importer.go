package importer

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"
	"time"

	"logsec-backend/internal/database"
	"logsec-backend/internal/queue"
	"logsec-backend/parser"
)

// JournalImporter handles importing journal files into the database
type JournalImporter struct {
	db           *sql.DB
	writeQueue   *queue.WriteQueue
	cache        *database.CacheManager
	journalsPath string
}

// NewJournalImporter creates a new importer
func NewJournalImporter(db *sql.DB, writeQueue *queue.WriteQueue, cache *database.CacheManager, journalsPath string) *JournalImporter {
	return &JournalImporter{
		db:           db,
		writeQueue:   writeQueue,
		cache:        cache,
		journalsPath: journalsPath,
	}
}

// ImportAll imports all journal files from the journals directory
func (ji *JournalImporter) ImportAll(ctx context.Context) error {
	log.Println("Starting full import of journal files...")

	// Find all .md files
	files, err := filepath.Glob(filepath.Join(ji.journalsPath, "*.md"))
	if err != nil {
		return fmt.Errorf("failed to glob journal files: %w", err)
	}

	log.Printf("Found %d journal files to import\n", len(files))

	// Import each file
	imported := 0
	failed := 0

	for _, file := range files {
		if err := ji.ImportFile(ctx, file); err != nil {
			log.Printf("Failed to import %s: %v\n", filepath.Base(file), err)
			failed++
		} else {
			imported++
		}
	}

	log.Printf("Import complete: %d imported, %d failed\n", imported, failed)

	// Rebuild cache indexes
	log.Println("Rebuilding cache indexes...")
	ji.cache.RebuildIndexes()

	return nil
}

// ImportFile imports a single journal file
func (ji *JournalImporter) ImportFile(ctx context.Context, filePath string) error {
	// Extract date from filename (e.g., "2025-01-15.md" -> "2025-01-15")
	filename := filepath.Base(filePath)
	pageID := strings.TrimSuffix(filename, ".md")
	pageID = strings.ReplaceAll(pageID, "_", "-") // Normalize underscores

	log.Printf("Importing %s...\n", pageID)

	// Read file
	content, err := os.ReadFile(filePath)
	if err != nil {
		return fmt.Errorf("failed to read file: %w", err)
	}

	lines := strings.Split(string(content), "\n")

	// Count words
	wordCount := 0
	for _, line := range lines {
		wordCount += len(strings.Fields(line))
	}

	// Create page
	if err := ji.createPage(ctx, pageID, pageID, filePath, wordCount); err != nil {
		return fmt.Errorf("failed to create page: %w", err)
	}

	// Parse hierarchical blocks
	hierarchicalBlocks := parser.BuildHierarchy(lines)

	// Flatten to get all blocks in order
	allBlocks := parser.FlattenHierarchy(hierarchicalBlocks)

	log.Printf("  Parsed %d blocks\n", len(allBlocks))

	// Create blocks in database
	for _, block := range allBlocks {
		if err := ji.createBlock(ctx, pageID, block); err != nil {
			return fmt.Errorf("failed to create block %s: %w", block.UUID, err)
		}

		// Create page refs
		for _, ref := range block.PageRefs {
			if err := ji.createPageRef(ctx, block.UUID, ref); err != nil {
				log.Printf("  Warning: failed to create page ref %s: %v\n", ref, err)
			}
		}

		// Create hashtags
		for _, tag := range block.Hashtags {
			if err := ji.createHashtag(ctx, block.UUID, tag); err != nil {
				log.Printf("  Warning: failed to create hashtag %s: %v\n", tag, err)
			}
		}

		// Add to cache
		ji.cache.PutBlock(&database.CachedBlock{
			UUID:       block.UUID,
			PageID:     pageID,
			ParentUUID: block.ParentUUID,
			Content:    block.Content,
			RawContent: block.RawContent,
			Level:      block.Level,
			OrderIndex: block.OrderIndex,
			Status:     block.Status,
			PageRefs:   block.PageRefs,
			Hashtags:   block.Hashtags,
			CreatedAt:  time.Now(),
			UpdatedAt:  time.Now(),
		})
	}

	return nil
}

// createPage creates a page entry
func (ji *JournalImporter) createPage(ctx context.Context, id, title, filePath string, wordCount int) error {
	op := queue.WriteOperation{
		Type:      queue.OpCreate,
		TableName: "pages",
		EntityID:  id,
		Data: map[string]interface{}{
			"id":         id,
			"title":      title,
			"file_path":  filePath,
			"word_count": wordCount,
			"is_journal": true,
		},
		Result: make(chan error, 1),
	}

	if err := ji.writeQueue.Enqueue(ctx, op); err != nil {
		return err
	}

	return <-op.Result
}

// createBlock creates a block entry
func (ji *JournalImporter) createBlock(ctx context.Context, pageID string, block *parser.HierarchicalBlock) error {
	op := queue.WriteOperation{
		Type:      queue.OpCreate,
		TableName: "blocks",
		EntityID:  block.UUID,
		Data: map[string]interface{}{
			"uuid":        block.UUID,
			"page_id":     pageID,
			"parent_uuid": block.ParentUUID,
			"content":     block.Content,
			"raw_content": block.RawContent,
			"level":       block.Level,
			"order_index": block.OrderIndex,
			"status":      block.Status,
		},
		Result: make(chan error, 1),
	}

	if err := ji.writeQueue.Enqueue(ctx, op); err != nil {
		return err
	}

	return <-op.Result
}

// createPageRef creates a page reference entry
func (ji *JournalImporter) createPageRef(ctx context.Context, blockUUID, referencedPage string) error {
	query := `INSERT OR IGNORE INTO page_refs (block_uuid, referenced_page) VALUES (?, ?)`

	_, err := ji.db.ExecContext(ctx, query, blockUUID, referencedPage)
	return err
}

// createHashtag creates a hashtag entry
func (ji *JournalImporter) createHashtag(ctx context.Context, blockUUID, tag string) error {
	query := `INSERT OR IGNORE INTO hashtags (block_uuid, tag) VALUES (?, ?)`

	_, err := ji.db.ExecContext(ctx, query, blockUUID, tag)
	return err
}

// GetImportStats returns import statistics
func (ji *JournalImporter) GetImportStats() (map[string]interface{}, error) {
	return database.GetStats(ji.db)
}
