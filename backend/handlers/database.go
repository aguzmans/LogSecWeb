package handlers

import (
	"database/sql"
	"logsec-backend/internal/database"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

// DatabaseHandler handles database-backed requests with hierarchical blocks
type DatabaseHandler struct {
	db    *sql.DB
	cache *database.CacheManager
}

// NewDatabaseHandler creates a new database handler
func NewDatabaseHandler(db *sql.DB, cache *database.CacheManager) *DatabaseHandler {
	return &DatabaseHandler{
		db:    db,
		cache: cache,
	}
}

// GetAllJournals returns all journal pages with hierarchical blocks
func (h *DatabaseHandler) GetAllJournals(c *gin.Context) {
	// Get filter parameters
	search := c.Query("search")
	startDate := c.Query("startDate")
	endDate := c.Query("endDate")
	pageRefs := c.QueryArray("pageRefs")
	hashtags := c.QueryArray("hashtags")

	// Build query
	query := `
		SELECT DISTINCT p.id, p.title, p.created_at, p.updated_at, p.word_count
		FROM pages p
		WHERE p.is_journal = 1
	`
	args := []interface{}{}

	// Apply filters
	if startDate != "" {
		query += " AND p.id >= ?"
		args = append(args, startDate)
	}
	if endDate != "" {
		query += " AND p.id <= ?"
		args = append(args, endDate)
	}
	if search != "" {
		query += ` AND p.id IN (
			SELECT DISTINCT page_id FROM blocks 
			WHERE content LIKE ?
		)`
		args = append(args, "%"+search+"%")
	}
	if len(pageRefs) > 0 {
		placeholders := make([]string, len(pageRefs))
		for i, ref := range pageRefs {
			placeholders[i] = "?"
			args = append(args, ref)
		}
		query += ` AND p.id IN (
			SELECT DISTINCT b.page_id FROM blocks b
			JOIN page_refs pr ON b.uuid = pr.block_uuid
			WHERE pr.referenced_page IN (` + strings.Join(placeholders, ",") + `)
		)`
	}
	if len(hashtags) > 0 {
		placeholders := make([]string, len(hashtags))
		for i, tag := range hashtags {
			placeholders[i] = "?"
			args = append(args, tag)
		}
		query += ` AND p.id IN (
			SELECT DISTINCT b.page_id FROM blocks b
			JOIN hashtags h ON b.uuid = h.block_uuid
			WHERE h.tag IN (` + strings.Join(placeholders, ",") + `)
		)`
	}

	query += " ORDER BY p.id DESC"

	// Execute query
	rows, err := h.db.Query(query, args...)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to query journals"})
		return
	}
	defer rows.Close()

	// Collect page IDs
	type JournalPage struct {
		ID        string `json:"date"`
		Title     string `json:"title"`
		CreatedAt int64  `json:"createdAt"`
		UpdatedAt int64  `json:"updatedAt"`
		WordCount int    `json:"wordCount"`
	}

	var journals []JournalPage
	pageIDs := []string{}

	for rows.Next() {
		var j JournalPage
		if err := rows.Scan(&j.ID, &j.Title, &j.CreatedAt, &j.UpdatedAt, &j.WordCount); err != nil {
			continue
		}
		journals = append(journals, j)
		pageIDs = append(pageIDs, j.ID)
	}

	// For each page, get hierarchical blocks
	result := make([]gin.H, 0, len(journals))
	for _, journal := range journals {
		blocks := h.cache.GetPageBlocks(journal.ID)

		// Build hierarchical structure
		timeEntries := buildHierarchicalEntries(blocks, h.cache)

		// Collect all page refs and hashtags
		allPageRefs := make(map[string]bool)
		allHashtags := make(map[string]bool)
		for _, block := range blocks {
			for _, ref := range block.PageRefs {
				allPageRefs[ref] = true
			}
			for _, tag := range block.Hashtags {
				allHashtags[tag] = true
			}
		}

		pageRefsList := make([]string, 0, len(allPageRefs))
		for ref := range allPageRefs {
			pageRefsList = append(pageRefsList, ref)
		}

		hashtagsList := make([]string, 0, len(allHashtags))
		for tag := range allHashtags {
			hashtagsList = append(hashtagsList, tag)
		}

		result = append(result, gin.H{
			"date":         journal.ID,
			"wordCount":    journal.WordCount,
			"entryCount":   len(timeEntries),
			"timeEntries":  timeEntries,
			"allPageRefs":  pageRefsList,
			"allHashtags":  hashtagsList,
		})
	}

	c.JSON(http.StatusOK, result)
}

// buildHierarchicalEntries builds a hierarchical structure from flat blocks
func buildHierarchicalEntries(blocks []*database.CachedBlock, cache *database.CacheManager) []gin.H {
	// Find root-level blocks (no parent or parent not in same page)
	entries := []gin.H{}

	for _, block := range blocks {
		// Only process top-level blocks (level 0)
		if block.Level == 0 {
			entry := blockToEntry(block, cache)
			entries = append(entries, entry)
		}
	}

	return entries
}

// blockToEntry converts a block and its children to an entry structure
func blockToEntry(block *database.CachedBlock, cache *database.CacheManager) gin.H {
	// Extract time if present (format: "HH:MM am/pm")
	time := extractTime(block.Content)

	// Get children blocks
	children := cache.GetChildBlocks(block.UUID)
	nestedItems := make([]string, 0, len(children))
	for _, child := range children {
		nestedItems = append(nestedItems, child.Content)
	}

	entry := gin.H{
		"time":        time,
		"content":     block.Content,
		"rawContent":  block.RawContent,
		"status":      block.Status,
		"pageRefs":    block.PageRefs,
		"hashtags":    block.Hashtags,
		"nestedItems": nestedItems,
		"level":       block.Level,
		"uuid":        block.UUID,
	}

	return entry
}

// extractTime extracts time from content (e.g., "10:30 am")
func extractTime(content string) string {
	// Simple regex to extract time in format "HH:MM am/pm"
	// For now, return empty string - will enhance later
	return ""
}

// GetJournalByDate returns a specific journal with hierarchical blocks
func (h *DatabaseHandler) GetJournalByDate(c *gin.Context) {
	date := c.Param("date")

	// Get page
	var wordCount int
	err := h.db.QueryRow(`
		SELECT word_count FROM pages WHERE id = ? AND is_journal = 1
	`, date).Scan(&wordCount)

	if err == sql.ErrNoRows {
		c.JSON(http.StatusNotFound, gin.H{"error": "Journal not found"})
		return
	}
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to query journal"})
		return
	}

	// Get hierarchical blocks
	blocks := h.cache.GetPageBlocks(date)
	timeEntries := buildHierarchicalEntries(blocks, h.cache)

	c.JSON(http.StatusOK, gin.H{
		"date":        date,
		"wordCount":   wordCount,
		"timeEntries": timeEntries,
	})
}

// GetBlock returns a specific block with its children
func (h *DatabaseHandler) GetBlock(c *gin.Context) {
	uuid := c.Param("uuid")

	block := h.cache.GetBlockOrNil(uuid)
	if block == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Block not found"})
		return
	}

	children := h.cache.GetChildBlocks(uuid)

	c.JSON(http.StatusOK, gin.H{
		"uuid":       block.UUID,
		"pageID":     block.PageID,
		"content":    block.Content,
		"rawContent": block.RawContent,
		"level":      block.Level,
		"status":     block.Status,
		"pageRefs":   block.PageRefs,
		"hashtags":   block.Hashtags,
		"children":   children,
	})
}

// SearchBlocks searches blocks by content
func (h *DatabaseHandler) SearchBlocks(c *gin.Context) {
	query := c.Query("q")
	if query == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Query parameter 'q' is required"})
		return
	}

	// Search in cache
	var results []*database.CachedBlock
	allBlocks := h.cache.GetAllBlocks()

	for _, block := range allBlocks {
		if strings.Contains(strings.ToLower(block.Content), strings.ToLower(query)) {
			results = append(results, block)
		}
	}

	c.JSON(http.StatusOK, gin.H{
		"results": results,
		"total":   len(results),
	})
}

// SaveJournal saves or updates a journal entry
func (h *DatabaseHandler) SaveJournal(c *gin.Context) {
	date := c.Param("date")

	var req struct {
		Content string `json:"content" binding:"required"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Start transaction
	tx, err := h.db.Begin()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to start transaction"})
		return
	}
	defer tx.Rollback()

	// Create or update page
	now := time.Now().Unix()
	_, err = tx.Exec(`
		INSERT INTO pages (id, title, is_journal, created_at, updated_at, word_count)
		VALUES (?, ?, 1, ?, ?, 0)
		ON CONFLICT(id) DO UPDATE SET updated_at = ?, word_count = 0
	`, date, date, now, now, now)

	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to save page"})
		return
	}

	// Delete existing blocks for this page
	_, err = tx.Exec(`DELETE FROM blocks WHERE page_id = ?`, date)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to delete old blocks"})
		return
	}

	// Parse content into blocks (simple line-based for now)
	// In production, you'd parse markdown bullets properly
	lines := strings.Split(req.Content, "\n")
	for i, line := range lines {
		if strings.TrimSpace(line) == "" {
			continue
		}

		// Count leading spaces for indentation level
		level := 0
		for _, ch := range line {
			if ch == ' ' || ch == '\t' {
				level++
			} else {
				break
			}
		}
		level = level / 2 // 2 spaces per indent

		content := strings.TrimSpace(line)
		blockUUID := uuid.New().String()

		_, err = tx.Exec(`
			INSERT INTO blocks (uuid, page_id, content, raw_content, level, created_at, updated_at, status)
			VALUES (?, ?, ?, ?, ?, ?, ?, '')
		`, blockUUID, date, content, line, level, now, now)

		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to save block"})
			return
		}

		_ = i // prevent unused variable error
	}

	// Commit transaction
	if err := tx.Commit(); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to commit transaction"})
		return
	}

	// Reload cache for this page
	h.cache.LoadFromDatabase(h.db)

	c.JSON(http.StatusOK, gin.H{"message": "Journal saved successfully", "date": date})
}

// GetStats returns database statistics
func (h *DatabaseHandler) GetStats(c *gin.Context) {
	stats, err := database.GetStats(h.db)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get stats"})
		return
	}

	// Get top page refs
	rows, err := h.db.Query(`
		SELECT referenced_page, COUNT(*) as count
		FROM page_refs
		GROUP BY referenced_page
		ORDER BY count DESC
		LIMIT 10
	`)
	if err == nil {
		defer rows.Close()
		topPageRefs := []gin.H{}
		for rows.Next() {
			var name string
			var count int
			if err := rows.Scan(&name, &count); err == nil {
				topPageRefs = append(topPageRefs, gin.H{"name": name, "count": count})
			}
		}
		stats["topPageRefs"] = topPageRefs
	}

	// Get top hashtags
	rows, err = h.db.Query(`
		SELECT tag, COUNT(*) as count
		FROM hashtags
		GROUP BY tag
		ORDER BY count DESC
		LIMIT 10
	`)
	if err == nil {
		defer rows.Close()
		topHashtags := []gin.H{}
		for rows.Next() {
			var name string
			var count int
			if err := rows.Scan(&name, &count); err == nil {
				topHashtags = append(topHashtags, gin.H{"name": name, "count": count})
			}
		}
		stats["topHashtags"] = topHashtags
	}

	// Get activity by date
	rows, err = h.db.Query(`
		SELECT p.id as date, COUNT(DISTINCT b.uuid) as entryCount, COALESCE(p.word_count, 0) as wordCount
		FROM pages p
		LEFT JOIN blocks b ON p.id = b.page_id
		WHERE p.is_journal = 1
		GROUP BY p.id
		ORDER BY p.id DESC
	`)
	if err == nil {
		defer rows.Close()
		activityByDate := []gin.H{}
		entriesByDate := gin.H{}
		for rows.Next() {
			var date string
			var entryCount, wordCount int
			if err := rows.Scan(&date, &entryCount, &wordCount); err == nil {
				activityByDate = append(activityByDate, gin.H{
					"date":       date,
					"entryCount": entryCount,
					"wordCount":  wordCount,
				})
				entriesByDate[date] = entryCount
			}
		}
		stats["activityByDate"] = activityByDate
		stats["entriesByDate"] = entriesByDate
	}

	// Add summary stats
	if totalBlocks, ok := stats["total_blocks"].(int64); ok {
		stats["totalEntries"] = totalBlocks
	}
	if totalWords, ok := stats["total_words"].(int64); ok {
		stats["totalWords"] = totalWords
	}

	// Get date range
	var startDate, endDate string
	h.db.QueryRow(`SELECT MIN(id), MAX(id) FROM pages WHERE is_journal = 1`).Scan(&startDate, &endDate)
	stats["dateRange"] = gin.H{
		"start": startDate,
		"end":   endDate,
	}

	c.JSON(http.StatusOK, stats)
}
