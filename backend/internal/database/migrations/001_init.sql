-- Initial schema for LogSec Dashboard
-- Compatible with Logseq markdown format

-- ============================================================================
-- PAGES TABLE
-- ============================================================================
-- Represents journal pages (one per .md file)
CREATE TABLE IF NOT EXISTS pages (
    id TEXT PRIMARY KEY,           -- Date in YYYY-MM-DD format or page name
    title TEXT NOT NULL,           -- Page title
    file_path TEXT NOT NULL,       -- Path to markdown file
    word_count INTEGER DEFAULT 0,  -- Total words in page
    created_at INTEGER NOT NULL,   -- Unix timestamp
    updated_at INTEGER NOT NULL,   -- Unix timestamp
    is_journal BOOLEAN DEFAULT 1   -- True for journal pages, false for regular pages
);

CREATE INDEX IF NOT EXISTS idx_pages_created ON pages(created_at DESC);
CREATE INDEX IF NOT EXISTS idx_pages_updated ON pages(updated_at DESC);
CREATE INDEX IF NOT EXISTS idx_pages_journal ON pages(is_journal);

-- ============================================================================
-- BLOCKS TABLE
-- ============================================================================
-- Represents individual blocks (bullets, paragraphs, etc.)
CREATE TABLE IF NOT EXISTS blocks (
    uuid TEXT PRIMARY KEY,              -- Unique block identifier
    page_id TEXT NOT NULL,              -- Reference to parent page
    parent_uuid TEXT,                   -- Reference to parent block (NULL for top-level)
    content TEXT NOT NULL,              -- Block content (plain text)
    raw_content TEXT,                   -- Original markdown content
    level INTEGER DEFAULT 0,            -- Indentation level (0 = top-level)
    order_index INTEGER NOT NULL,       -- Position among siblings
    version INTEGER DEFAULT 1,          -- For optimistic concurrency control
    status TEXT,                        -- Done, Pending, In Progress
    created_at INTEGER NOT NULL,        -- Unix timestamp
    updated_at INTEGER NOT NULL,        -- Unix timestamp

    FOREIGN KEY (page_id) REFERENCES pages(id) ON DELETE CASCADE,
    FOREIGN KEY (parent_uuid) REFERENCES blocks(uuid) ON DELETE CASCADE
);

CREATE INDEX IF NOT EXISTS idx_blocks_page ON blocks(page_id);
CREATE INDEX IF NOT EXISTS idx_blocks_parent ON blocks(parent_uuid);
CREATE INDEX IF NOT EXISTS idx_blocks_level ON blocks(level);
CREATE INDEX IF NOT EXISTS idx_blocks_order ON blocks(page_id, order_index);
CREATE INDEX IF NOT EXISTS idx_blocks_created ON blocks(created_at DESC);
CREATE INDEX IF NOT EXISTS idx_blocks_updated ON blocks(updated_at DESC);

-- Full-text search on block content
-- Note: FTS5 requires SQLite to be compiled with FTS5 support
-- In Docker, we'll use build tags to enable this
-- For now, we'll create a regular index for text search
CREATE INDEX IF NOT EXISTS idx_blocks_content ON blocks(content);

-- ============================================================================
-- PAGE REFERENCES TABLE
-- ============================================================================
-- Tracks [[page]] references from blocks
CREATE TABLE IF NOT EXISTS page_refs (
    block_uuid TEXT NOT NULL,
    referenced_page TEXT NOT NULL,     -- Name of referenced page

    PRIMARY KEY (block_uuid, referenced_page),
    FOREIGN KEY (block_uuid) REFERENCES blocks(uuid) ON DELETE CASCADE
);

CREATE INDEX IF NOT EXISTS idx_page_refs_page ON page_refs(referenced_page);
CREATE INDEX IF NOT EXISTS idx_page_refs_block ON page_refs(block_uuid);

-- ============================================================================
-- HASHTAGS TABLE
-- ============================================================================
-- Tracks #hashtag usage in blocks
CREATE TABLE IF NOT EXISTS hashtags (
    block_uuid TEXT NOT NULL,
    tag TEXT NOT NULL,                  -- Hashtag without # prefix

    PRIMARY KEY (block_uuid, tag),
    FOREIGN KEY (block_uuid) REFERENCES blocks(uuid) ON DELETE CASCADE
);

CREATE INDEX IF NOT EXISTS idx_hashtags_tag ON hashtags(tag);
CREATE INDEX IF NOT EXISTS idx_hashtags_block ON hashtags(block_uuid);

-- ============================================================================
-- METADATA TABLE
-- ============================================================================
-- Stores application metadata (schema version, last sync, etc.)
CREATE TABLE IF NOT EXISTS metadata (
    key TEXT PRIMARY KEY,
    value TEXT,
    updated_at INTEGER NOT NULL
);

-- Insert initial metadata
INSERT INTO metadata (key, value, updated_at) VALUES
    ('schema_version', '1', strftime('%s', 'now')),
    ('last_full_sync', '0', strftime('%s', 'now')),
    ('total_blocks', '0', strftime('%s', 'now'))
ON CONFLICT(key) DO NOTHING;

-- ============================================================================
-- STATISTICS VIEW
-- ============================================================================
-- Aggregated statistics for quick access
CREATE VIEW IF NOT EXISTS stats_summary AS
SELECT
    COALESCE(COUNT(DISTINCT p.id), 0) as total_pages,
    COALESCE(COUNT(DISTINCT b.uuid), 0) as total_blocks,
    COALESCE(SUM(p.word_count), 0) as total_words,
    COALESCE(COUNT(DISTINCT pr.referenced_page), 0) as total_page_refs,
    COALESCE(COUNT(DISTINCT h.tag), 0) as total_hashtags,
    COALESCE(MAX(p.updated_at), 0) as last_update
FROM pages p
LEFT JOIN blocks b ON b.page_id = p.id
LEFT JOIN page_refs pr ON pr.block_uuid = b.uuid
LEFT JOIN hashtags h ON h.block_uuid = b.uuid;

-- ============================================================================
-- FULL-TEXT SEARCH SETUP (FTS5)
-- ============================================================================
-- Note: FTS5 support will be added in a separate optional migration
-- when running in environments with FTS5-enabled SQLite builds
-- For now, we use regular LIKE queries with the idx_blocks_content index
