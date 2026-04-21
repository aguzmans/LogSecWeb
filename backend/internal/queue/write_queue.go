package queue

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"sync"
	"time"
)

var (
	ErrQueueFull    = errors.New("write queue is full")
	ErrQueueClosed  = errors.New("write queue is closed")
	ErrTimeout      = errors.New("operation timeout")
)

// OperationType defines the type of write operation
type OperationType string

const (
	OpCreate OperationType = "CREATE"
	OpUpdate OperationType = "UPDATE"
	OpDelete OperationType = "DELETE"
)

// WriteOperation represents a single write operation
type WriteOperation struct {
	ID        string                 // Unique operation ID
	Type      OperationType          // CREATE, UPDATE, DELETE
	TableName string                 // Target table (blocks, pages, etc.)
	EntityID  string                 // Block UUID or Page ID
	Data      map[string]interface{} // Operation data
	Timestamp time.Time              // When operation was created
	Result    chan error             // Channel to send result back to caller
}

// WriteQueue manages sequential write operations with ACID compliance
type WriteQueue struct {
	queue   chan WriteOperation
	db      *sql.DB
	mu      sync.Mutex
	done    chan struct{}
	closed  bool
	closeMu sync.RWMutex

	// Metrics
	metrics WriteQueueMetrics
	metricsMu sync.Mutex
}

// WriteQueueMetrics tracks queue performance
type WriteQueueMetrics struct {
	TotalOperations   int64
	SuccessfulWrites  int64
	FailedWrites      int64
	AverageLatency    time.Duration
	QueueDepth        int
	LastOperation     time.Time
}

// NewWriteQueue creates a new write queue
func NewWriteQueue(db *sql.DB, bufferSize int) *WriteQueue {
	wq := &WriteQueue{
		queue: make(chan WriteOperation, bufferSize),
		db:    db,
		done:  make(chan struct{}),
	}

	// Start background worker
	go wq.processQueue()

	return wq
}

// Enqueue adds an operation to the queue
func (wq *WriteQueue) Enqueue(ctx context.Context, op WriteOperation) error {
	wq.closeMu.RLock()
	if wq.closed {
		wq.closeMu.RUnlock()
		return ErrQueueClosed
	}
	wq.closeMu.RUnlock()

	// Set timestamp if not set
	if op.Timestamp.IsZero() {
		op.Timestamp = time.Now()
	}

	// Try to enqueue with timeout
	select {
	case wq.queue <- op:
		wq.metricsMu.Lock()
		wq.metrics.TotalOperations++
		wq.metrics.QueueDepth = len(wq.queue)
		wq.metricsMu.Unlock()
		return nil

	case <-ctx.Done():
		return ctx.Err()

	case <-time.After(5 * time.Second):
		return ErrQueueFull
	}
}

// processQueue is the main worker loop
func (wq *WriteQueue) processQueue() {
	for op := range wq.queue {
		start := time.Now()

		// Execute operation with exclusive lock
		wq.mu.Lock()
		err := wq.executeOperation(op)
		wq.mu.Unlock()

		duration := time.Since(start)

		// Update metrics
		wq.metricsMu.Lock()
		if err != nil {
			wq.metrics.FailedWrites++
		} else {
			wq.metrics.SuccessfulWrites++
		}
		wq.metrics.AverageLatency = (wq.metrics.AverageLatency + duration) / 2
		wq.metrics.LastOperation = time.Now()
		wq.metrics.QueueDepth = len(wq.queue)
		wq.metricsMu.Unlock()

		// Send result back to caller
		if op.Result != nil {
			op.Result <- err
			close(op.Result)
		}
	}

	close(wq.done)
}

// executeOperation executes a single operation with transaction
func (wq *WriteQueue) executeOperation(op WriteOperation) error {
	// Begin transaction
	tx, err := wq.db.BeginTx(context.Background(), nil)
	if err != nil {
		return fmt.Errorf("failed to begin transaction: %w", err)
	}
	defer tx.Rollback()

	// Execute based on operation type
	switch op.Type {
	case OpCreate:
		err = wq.create(tx, op)
	case OpUpdate:
		err = wq.update(tx, op)
	case OpDelete:
		err = wq.delete(tx, op)
	default:
		return fmt.Errorf("unknown operation type: %s", op.Type)
	}

	if err != nil {
		return fmt.Errorf("failed to execute %s: %w", op.Type, err)
	}

	// Commit transaction
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("failed to commit transaction: %w", err)
	}

	return nil
}

// create handles CREATE operations
func (wq *WriteQueue) create(tx *sql.Tx, op WriteOperation) error {
	switch op.TableName {
	case "blocks":
		return wq.createBlock(tx, op.Data)
	case "pages":
		return wq.createPage(tx, op.Data)
	default:
		return fmt.Errorf("unsupported table: %s", op.TableName)
	}
}

// update handles UPDATE operations
func (wq *WriteQueue) update(tx *sql.Tx, op WriteOperation) error {
	switch op.TableName {
	case "blocks":
		return wq.updateBlock(tx, op.EntityID, op.Data)
	case "pages":
		return wq.updatePage(tx, op.EntityID, op.Data)
	default:
		return fmt.Errorf("unsupported table: %s", op.TableName)
	}
}

// delete handles DELETE operations
func (wq *WriteQueue) delete(tx *sql.Tx, op WriteOperation) error {
	switch op.TableName {
	case "blocks":
		return wq.deleteBlock(tx, op.EntityID)
	case "pages":
		return wq.deletePage(tx, op.EntityID)
	default:
		return fmt.Errorf("unsupported table: %s", op.TableName)
	}
}

// createBlock creates a new block
func (wq *WriteQueue) createBlock(tx *sql.Tx, data map[string]interface{}) error {
	query := `
		INSERT INTO blocks (
			uuid, page_id, parent_uuid, content, raw_content,
			level, order_index, status, created_at, updated_at
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`

	now := time.Now().Unix()

	_, err := tx.Exec(query,
		data["uuid"],
		data["page_id"],
		data["parent_uuid"],
		data["content"],
		data["raw_content"],
		data["level"],
		data["order_index"],
		data["status"],
		now,
		now,
	)

	return err
}

// updateBlock updates an existing block with optimistic concurrency control
func (wq *WriteQueue) updateBlock(tx *sql.Tx, uuid string, data map[string]interface{}) error {
	// Get current version
	var currentVersion int
	err := tx.QueryRow("SELECT version FROM blocks WHERE uuid = ?", uuid).Scan(&currentVersion)
	if err != nil {
		return fmt.Errorf("block not found: %w", err)
	}

	// Check version if provided (optimistic concurrency)
	if expectedVersion, ok := data["version"].(int); ok {
		if currentVersion != expectedVersion {
			return fmt.Errorf("version conflict: expected %d, got %d", expectedVersion, currentVersion)
		}
	}

	query := `
		UPDATE blocks
		SET content = ?, version = version + 1, updated_at = ?
		WHERE uuid = ?
	`

	result, err := tx.Exec(query,
		data["content"],
		time.Now().Unix(),
		uuid,
	)

	if err != nil {
		return err
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if rows == 0 {
		return errors.New("block not found")
	}

	return nil
}

// deleteBlock deletes a block
func (wq *WriteQueue) deleteBlock(tx *sql.Tx, uuid string) error {
	result, err := tx.Exec("DELETE FROM blocks WHERE uuid = ?", uuid)
	if err != nil {
		return err
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if rows == 0 {
		return errors.New("block not found")
	}

	return nil
}

// createPage creates a new page
func (wq *WriteQueue) createPage(tx *sql.Tx, data map[string]interface{}) error {
	query := `
		INSERT INTO pages (id, title, file_path, word_count, created_at, updated_at, is_journal)
		VALUES (?, ?, ?, ?, ?, ?, ?)
	`

	now := time.Now().Unix()

	_, err := tx.Exec(query,
		data["id"],
		data["title"],
		data["file_path"],
		data["word_count"],
		now,
		now,
		data["is_journal"],
	)

	return err
}

// updatePage updates an existing page
func (wq *WriteQueue) updatePage(tx *sql.Tx, id string, data map[string]interface{}) error {
	query := `
		UPDATE pages
		SET word_count = ?, updated_at = ?
		WHERE id = ?
	`

	result, err := tx.Exec(query,
		data["word_count"],
		time.Now().Unix(),
		id,
	)

	if err != nil {
		return err
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if rows == 0 {
		return errors.New("page not found")
	}

	return nil
}

// deletePage deletes a page
func (wq *WriteQueue) deletePage(tx *sql.Tx, id string) error {
	result, err := tx.Exec("DELETE FROM pages WHERE id = ?", id)
	if err != nil {
		return err
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if rows == 0 {
		return errors.New("page not found")
	}

	return nil
}

// Close gracefully shuts down the write queue
func (wq *WriteQueue) Close() error {
	wq.closeMu.Lock()
	if wq.closed {
		wq.closeMu.Unlock()
		return ErrQueueClosed
	}
	wq.closed = true
	wq.closeMu.Unlock()

	close(wq.queue)
	<-wq.done

	return nil
}

// GetMetrics returns current queue metrics
func (wq *WriteQueue) GetMetrics() WriteQueueMetrics {
	wq.metricsMu.Lock()
	defer wq.metricsMu.Unlock()

	wq.metrics.QueueDepth = len(wq.queue)
	return wq.metrics
}

// HealthCheck returns queue health status
func (wq *WriteQueue) HealthCheck() map[string]interface{} {
	metrics := wq.GetMetrics()

	return map[string]interface{}{
		"queue_depth":        metrics.QueueDepth,
		"total_operations":   metrics.TotalOperations,
		"successful_writes":  metrics.SuccessfulWrites,
		"failed_writes":      metrics.FailedWrites,
		"average_latency_ms": metrics.AverageLatency.Milliseconds(),
		"last_operation":     metrics.LastOperation,
	}
}
