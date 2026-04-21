package database

import (
	"database/sql"
	"fmt"
	"sort"
	"sync"
	"time"
)

// CacheManager handles in-memory caching for fast queries
type CacheManager struct {
	// Block cache: uuid -> Block
	blocks map[string]*CachedBlock
	blocksMu sync.RWMutex

	// Index caches for fast lookups
	pageIndex map[string][]string // pageID -> []blockUUIDs
	refIndex  map[string][]string // pageRef -> []blockUUIDs
	tagIndex  map[string][]string // tag -> []blockUUIDs
	dateIndex map[string][]string // date -> []blockUUIDs
	indexMu   sync.RWMutex

	// Cache statistics
	stats CacheStats
	statsMu sync.Mutex
}

// CachedBlock represents a block in memory
type CachedBlock struct {
	UUID        string
	PageID      string
	ParentUUID  *string
	Content     string
	RawContent  string
	Level       int
	OrderIndex  int
	Version     int
	Status      string
	PageRefs    []string
	Hashtags    []string
	CreatedAt   time.Time
	UpdatedAt   time.Time
	CachedAt    time.Time
}

// CacheStats tracks cache performance metrics
type CacheStats struct {
	Hits         int64
	Misses       int64
	Evictions    int64
	TotalBlocks  int
	LastRefresh  time.Time
}

// NewCacheManager creates a new cache manager
func NewCacheManager() *CacheManager {
	return &CacheManager{
		blocks:    make(map[string]*CachedBlock),
		pageIndex: make(map[string][]string),
		refIndex:  make(map[string][]string),
		tagIndex:  make(map[string][]string),
		dateIndex: make(map[string][]string),
		stats: CacheStats{
			LastRefresh: time.Now(),
		},
	}
}

// GetBlock retrieves a block from cache
func (cm *CacheManager) GetBlock(uuid string) (*CachedBlock, bool) {
	cm.blocksMu.RLock()
	defer cm.blocksMu.RUnlock()

	block, exists := cm.blocks[uuid]

	cm.statsMu.Lock()
	if exists {
		cm.stats.Hits++
	} else {
		cm.stats.Misses++
	}
	cm.statsMu.Unlock()

	return block, exists
}

// PutBlock adds or updates a block in cache
func (cm *CacheManager) PutBlock(block *CachedBlock) {
	cm.blocksMu.Lock()
	defer cm.blocksMu.Unlock()

	block.CachedAt = time.Now()
	cm.blocks[block.UUID] = block

	cm.statsMu.Lock()
	cm.stats.TotalBlocks = len(cm.blocks)
	cm.statsMu.Unlock()
}

// DeleteBlock removes a block from cache
func (cm *CacheManager) DeleteBlock(uuid string) {
	cm.blocksMu.Lock()
	defer cm.blocksMu.Unlock()

	delete(cm.blocks, uuid)

	cm.statsMu.Lock()
	cm.stats.TotalBlocks = len(cm.blocks)
	cm.stats.Evictions++
	cm.statsMu.Unlock()
}

// GetBlocksByPage returns all blocks for a page (fast indexed lookup)
func (cm *CacheManager) GetBlocksByPage(pageID string) []string {
	cm.indexMu.RLock()
	defer cm.indexMu.RUnlock()

	if uuids, exists := cm.pageIndex[pageID]; exists {
		cm.statsMu.Lock()
		cm.stats.Hits++
		cm.statsMu.Unlock()
		return uuids
	}

	cm.statsMu.Lock()
	cm.stats.Misses++
	cm.statsMu.Unlock()
	return nil
}

// GetBlocksByPageRef returns all blocks that reference a page
func (cm *CacheManager) GetBlocksByPageRef(pageRef string) []string {
	cm.indexMu.RLock()
	defer cm.indexMu.RUnlock()

	if uuids, exists := cm.refIndex[pageRef]; exists {
		cm.statsMu.Lock()
		cm.stats.Hits++
		cm.statsMu.Unlock()
		return uuids
	}

	cm.statsMu.Lock()
	cm.stats.Misses++
	cm.statsMu.Unlock()
	return nil
}

// GetBlocksByTag returns all blocks with a specific tag
func (cm *CacheManager) GetBlocksByTag(tag string) []string {
	cm.indexMu.RLock()
	defer cm.indexMu.RUnlock()

	if uuids, exists := cm.tagIndex[tag]; exists {
		cm.statsMu.Lock()
		cm.stats.Hits++
		cm.statsMu.Unlock()
		return uuids
	}

	cm.statsMu.Lock()
	cm.stats.Misses++
	cm.statsMu.Unlock()
	return nil
}

// GetBlocksByDate returns all blocks for a specific date
func (cm *CacheManager) GetBlocksByDate(date string) []string {
	cm.indexMu.RLock()
	defer cm.indexMu.RUnlock()

	if uuids, exists := cm.dateIndex[date]; exists {
		cm.statsMu.Lock()
		cm.stats.Hits++
		cm.statsMu.Unlock()
		return uuids
	}

	cm.statsMu.Lock()
	cm.stats.Misses++
	cm.statsMu.Unlock()
	return nil
}

// RebuildIndexes rebuilds all indexes from the block cache
func (cm *CacheManager) RebuildIndexes() {
	cm.blocksMu.RLock()
	defer cm.blocksMu.RUnlock()

	cm.indexMu.Lock()
	defer cm.indexMu.Unlock()

	// Clear existing indexes
	cm.pageIndex = make(map[string][]string)
	cm.refIndex = make(map[string][]string)
	cm.tagIndex = make(map[string][]string)
	cm.dateIndex = make(map[string][]string)

	// Rebuild indexes from blocks
	for uuid, block := range cm.blocks {
		// Page index
		cm.pageIndex[block.PageID] = append(cm.pageIndex[block.PageID], uuid)

		// Page ref index
		for _, ref := range block.PageRefs {
			cm.refIndex[ref] = append(cm.refIndex[ref], uuid)
		}

		// Tag index
		for _, tag := range block.Hashtags {
			cm.tagIndex[tag] = append(cm.tagIndex[tag], uuid)
		}

		// Date index (extract date from pageID)
		cm.dateIndex[block.PageID] = append(cm.dateIndex[block.PageID], uuid)
	}

	cm.statsMu.Lock()
	cm.stats.LastRefresh = time.Now()
	cm.statsMu.Unlock()
}

// InvalidateByPage removes all blocks for a page from cache
func (cm *CacheManager) InvalidateByPage(pageID string) {
	cm.indexMu.RLock()
	uuids := cm.pageIndex[pageID]
	cm.indexMu.RUnlock()

	cm.blocksMu.Lock()
	for _, uuid := range uuids {
		delete(cm.blocks, uuid)
	}
	cm.blocksMu.Unlock()

	// Rebuild indexes to remove references
	cm.RebuildIndexes()

	cm.statsMu.Lock()
	cm.stats.Evictions += int64(len(uuids))
	cm.stats.TotalBlocks = len(cm.blocks)
	cm.statsMu.Unlock()
}

// Clear removes all entries from cache
func (cm *CacheManager) Clear() {
	cm.blocksMu.Lock()
	cm.blocks = make(map[string]*CachedBlock)
	cm.blocksMu.Unlock()

	cm.indexMu.Lock()
	cm.pageIndex = make(map[string][]string)
	cm.refIndex = make(map[string][]string)
	cm.tagIndex = make(map[string][]string)
	cm.dateIndex = make(map[string][]string)
	cm.indexMu.Unlock()

	cm.statsMu.Lock()
	cm.stats = CacheStats{
		LastRefresh: time.Now(),
	}
	cm.statsMu.Unlock()
}

// GetStats returns cache statistics
func (cm *CacheManager) GetStats() CacheStats {
	cm.statsMu.Lock()
	defer cm.statsMu.Unlock()

	return cm.stats
}

// Size returns the number of blocks in cache
func (cm *CacheManager) Size() int {
	cm.blocksMu.RLock()
	defer cm.blocksMu.RUnlock()

	return len(cm.blocks)
}

// HitRate returns the cache hit rate as a percentage
func (cm *CacheManager) HitRate() float64 {
	cm.statsMu.Lock()
	defer cm.statsMu.Unlock()

	total := cm.stats.Hits + cm.stats.Misses
	if total == 0 {
		return 0.0
	}

	return float64(cm.stats.Hits) / float64(total) * 100.0
}
// LoadFromDatabase loads all blocks from database into cache
func (cm *CacheManager) LoadFromDatabase(db *sql.DB) error {
	// Query all blocks
	rows, err := db.Query(`
		SELECT uuid, page_id, parent_uuid, content, raw_content, level, order_index, version, status, created_at, updated_at
		FROM blocks
		ORDER BY page_id, order_index
	`)
	if err != nil {
		return fmt.Errorf("failed to query blocks: %w", err)
	}
	defer rows.Close()

	// Load blocks into cache
	for rows.Next() {
		var block CachedBlock
		var parentUUID sql.NullString
		var createdAt, updatedAt int64

		err := rows.Scan(
			&block.UUID,
			&block.PageID,
			&parentUUID,
			&block.Content,
			&block.RawContent,
			&block.Level,
			&block.OrderIndex,
			&block.Version,
			&block.Status,
			&createdAt,
			&updatedAt,
		)
		if err != nil {
			continue
		}

		if parentUUID.Valid {
			block.ParentUUID = &parentUUID.String
		}

		block.CreatedAt = time.Unix(createdAt, 0)
		block.UpdatedAt = time.Unix(updatedAt, 0)

		// Load page refs
		pageRefs, err := cm.loadPageRefs(db, block.UUID)
		if err == nil {
			block.PageRefs = pageRefs
		}

		// Load hashtags
		hashtags, err := cm.loadHashtags(db, block.UUID)
		if err == nil {
			block.Hashtags = hashtags
		}

		cm.PutBlock(&block)
	}

	// Rebuild indexes
	cm.RebuildIndexes()

	return nil
}

// loadPageRefs loads page references for a block
func (cm *CacheManager) loadPageRefs(db *sql.DB, blockUUID string) ([]string, error) {
	rows, err := db.Query(`SELECT referenced_page FROM page_refs WHERE block_uuid = ?`, blockUUID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	refs := []string{}
	for rows.Next() {
		var ref string
		if err := rows.Scan(&ref); err == nil {
			refs = append(refs, ref)
		}
	}

	return refs, nil
}

// loadHashtags loads hashtags for a block
func (cm *CacheManager) loadHashtags(db *sql.DB, blockUUID string) ([]string, error) {
	rows, err := db.Query(`SELECT tag FROM hashtags WHERE block_uuid = ?`, blockUUID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	tags := []string{}
	for rows.Next() {
		var tag string
		if err := rows.Scan(&tag); err == nil {
			tags = append(tags, tag)
		}
	}

	return tags, nil
}

// GetChildBlocks returns all child blocks of a parent block
func (cm *CacheManager) GetChildBlocks(parentUUID string) []*CachedBlock {
	cm.blocksMu.RLock()
	defer cm.blocksMu.RUnlock()

	children := []*CachedBlock{}
	for _, block := range cm.blocks {
		if block.ParentUUID != nil && *block.ParentUUID == parentUUID {
			children = append(children, block)
		}
	}

	// Sort by order_index
	sort.Slice(children, func(i, j int) bool {
		return children[i].OrderIndex < children[j].OrderIndex
	})

	return children
}

// GetAllBlocks returns all blocks in cache
func (cm *CacheManager) GetAllBlocks() []*CachedBlock {
	cm.blocksMu.RLock()
	defer cm.blocksMu.RUnlock()

	blocks := make([]*CachedBlock, 0, len(cm.blocks))
	for _, block := range cm.blocks {
		blocks = append(blocks, block)
	}

	return blocks
}

// GetBlockOrNil returns a single block or nil if not found (convenience method for handlers)
func (cm *CacheManager) GetBlockOrNil(uuid string) *CachedBlock {
	block, exists := cm.GetBlock(uuid)
	if !exists {
		return nil
	}
	return block
}

// GetPageBlocks returns actual CachedBlock objects (not just UUIDs) for a page
func (cm *CacheManager) GetPageBlocks(pageID string) []*CachedBlock {
	uuids := cm.GetBlocksByPage(pageID)
	if uuids == nil {
		return nil
	}

	blocks := make([]*CachedBlock, 0, len(uuids))
	cm.blocksMu.RLock()
	defer cm.blocksMu.RUnlock()

	for _, uuid := range uuids {
		if block, exists := cm.blocks[uuid]; exists {
			blocks = append(blocks, block)
		}
	}

	// Sort by order_index
	sort.Slice(blocks, func(i, j int) bool {
		return blocks[i].OrderIndex < blocks[j].OrderIndex
	})

	return blocks
}
