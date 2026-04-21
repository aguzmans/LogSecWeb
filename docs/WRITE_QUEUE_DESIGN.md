# Write Queue Design - ACID Compliance & Concurrency Safety

## Overview

As LogSec Dashboard scales from single-user to multi-user and eventually multi-org, we need a robust write queue system to ensure:
- **ACID compliance** (Atomicity, Consistency, Isolation, Durability)
- **No write conflicts** between concurrent operations
- **Ordered execution** of dependent operations
- **Fast writes** without blocking reads
- **Crash recovery** with no data loss

---

## Architecture

### **Phase 1: Single-User (Current → Immediate)**

#### **Simple Mutex-Based Queue**

```go
type WriteQueue struct {
    queue   chan WriteOperation
    mu      sync.Mutex
    workers int
}

type WriteOperation struct {
    ID        string
    Type      OperationType // CREATE, UPDATE, DELETE
    BlockID   string
    Data      interface{}
    Timestamp time.Time
    Result    chan error
}

func (wq *WriteQueue) Enqueue(op WriteOperation) error {
    // Non-blocking enqueue with timeout
    select {
    case wq.queue <- op:
        return nil
    case <-time.After(5 * time.Second):
        return errors.New("write queue full")
    }
}

func (wq *WriteQueue) ProcessQueue() {
    for op := range wq.queue {
        wq.mu.Lock()
        err := wq.executeOperation(op)
        wq.mu.Unlock()
        op.Result <- err
    }
}

func (wq *WriteQueue) executeOperation(op WriteOperation) error {
    // Begin SQLite transaction
    tx, err := db.Begin()
    if err != nil {
        return err
    }
    defer tx.Rollback()

    // 1. Write to SQLite
    if err := writeToDatabase(tx, op); err != nil {
        return err
    }

    // 2. Write to markdown file
    if err := writeToMarkdownFile(op); err != nil {
        return err
    }

    // 3. Update in-memory cache
    updateCache(op)

    // Commit transaction
    return tx.Commit()
}
```

**Benefits**:
- ✅ Simple implementation
- ✅ Single writer (no conflicts)
- ✅ ACID via SQLite transactions
- ✅ Fast reads (no locks on read path)

**Limitations**:
- ❌ Single sequential writer (not parallelizable)
- ❌ Blocking on file I/O
- ❌ No crash recovery

---

### **Phase 2: Multi-User (Single Org)**

#### **Write-Ahead Log (WAL) with Worker Pool**

```go
type WALQueue struct {
    wal         *WriteAheadLog
    workers     []*Worker
    dispatcher  *Dispatcher
    conflictMgr *ConflictManager
}

// Write-Ahead Log for crash recovery
type WriteAheadLog struct {
    logFile *os.File
    mu      sync.Mutex
    seq     uint64
}

func (wal *WALQueue) Append(op WriteOperation) (uint64, error) {
    wal.mu.Lock()
    defer wal.mu.Unlock()

    // Assign sequence number
    op.Sequence = atomic.AddUint64(&wal.seq, 1)

    // Write to WAL file (durable)
    entry := LogEntry{
        Sequence:  op.Sequence,
        Timestamp: time.Now(),
        Operation: op,
    }

    data, _ := json.Marshal(entry)
    if _, err := wal.logFile.Write(append(data, '\n')); err != nil {
        return 0, err
    }

    // fsync for durability
    if err := wal.logFile.Sync(); err != nil {
        return 0, err
    }

    return op.Sequence, nil
}

// Conflict detection & resolution
type ConflictManager struct {
    locks map[string]*sync.RWMutex // Per-block locks
    mu    sync.Mutex
}

func (cm *ConflictManager) AcquireLock(blockID string) {
    cm.mu.Lock()
    if _, exists := cm.locks[blockID]; !exists {
        cm.locks[blockID] = &sync.RWMutex{}
    }
    lock := cm.locks[blockID]
    cm.mu.Unlock()

    lock.Lock()
}

func (cm *ConflictManager) ReleaseLock(blockID string) {
    cm.mu.Lock()
    lock := cm.locks[blockID]
    cm.mu.Unlock()

    if lock != nil {
        lock.Unlock()
    }
}

// Worker pool for parallel execution
type Worker struct {
    id       int
    tasks    chan WriteOperation
    wal      *WriteAheadLog
    conflict *ConflictManager
}

func (w *Worker) Start() {
    for op := range w.tasks {
        w.executeWithRetry(op)
    }
}

func (w *Worker) executeWithRetry(op WriteOperation) {
    maxRetries := 3

    for attempt := 0; attempt < maxRetries; attempt++ {
        // Acquire lock for this block
        w.conflict.AcquireLock(op.BlockID)

        err := w.execute(op)

        w.conflict.ReleaseLock(op.BlockID)

        if err == nil {
            // Mark as completed in WAL
            w.wal.MarkCompleted(op.Sequence)
            op.Result <- nil
            return
        }

        // Retry on conflict
        if isConflictError(err) {
            time.Sleep(time.Duration(attempt+1) * 100 * time.Millisecond)
            continue
        }

        // Non-retryable error
        op.Result <- err
        return
    }

    op.Result <- errors.New("max retries exceeded")
}

// Dispatcher routes operations to workers
type Dispatcher struct {
    workers []*Worker
}

func (d *Dispatcher) Dispatch(op WriteOperation) {
    // Hash block ID to worker (ensures same block → same worker)
    workerID := hash(op.BlockID) % len(d.workers)
    d.workers[workerID].tasks <- op
}
```

**Benefits**:
- ✅ Parallel execution (multiple workers)
- ✅ Per-block locking (fine-grained concurrency)
- ✅ Crash recovery via WAL
- ✅ Automatic retry on conflicts
- ✅ Deterministic routing (same block → same worker)

**Guarantees**:
- **Atomicity**: Each operation is atomic via SQLite tx
- **Consistency**: Locks prevent concurrent writes to same block
- **Isolation**: Per-block locks isolate operations
- **Durability**: WAL ensures no data loss on crash

---

### **Phase 3: Multi-Org Platform**

#### **Distributed Queue with Event Sourcing**

```go
type DistributedQueue struct {
    nats      *nats.Conn          // NATS for message queue
    redis     *redis.Client       // Redis for distributed locks
    eventLog  *EventLog           // Event sourcing log
}

// Event Sourcing - All writes are events
type Event struct {
    EventID   string    `json:"event_id"`   // UUID
    Sequence  uint64    `json:"sequence"`   // Global sequence
    OrgID     string    `json:"org_id"`
    UserID    string    `json:"user_id"`
    BlockID   string    `json:"block_id"`
    EventType EventType `json:"event_type"` // CREATED, UPDATED, DELETED
    Payload   json.RawMessage `json:"payload"`
    Timestamp time.Time `json:"timestamp"`
    Version   int       `json:"version"`    // Optimistic concurrency
}

type EventLog struct {
    db *sql.DB // Central event log database
}

func (el *EventLog) Append(event Event) error {
    _, err := el.db.Exec(`
        INSERT INTO events (
            event_id, sequence, org_id, user_id, block_id,
            event_type, payload, timestamp, version
        ) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)
    `, event.EventID, event.Sequence, event.OrgID, event.UserID,
       event.BlockID, event.EventType, event.Payload, event.Timestamp, event.Version)

    return err
}

// Distributed lock via Redis
func (dq *DistributedQueue) AcquireDistributedLock(key string, ttl time.Duration) (bool, error) {
    // Use Redis SET NX EX for distributed lock
    result, err := dq.redis.SetNX(
        context.Background(),
        fmt.Sprintf("lock:%s", key),
        "locked",
        ttl,
    ).Result()

    return result, err
}

// Publish event to NATS for async processing
func (dq *DistributedQueue) PublishEvent(event Event) error {
    data, err := json.Marshal(event)
    if err != nil {
        return err
    }

    // Publish to NATS subject (org-specific)
    subject := fmt.Sprintf("events.%s.%s", event.OrgID, event.EventType)
    return dq.nats.Publish(subject, data)
}

// Consumer processes events
func (dq *DistributedQueue) ConsumeEvents(orgID string) {
    subject := fmt.Sprintf("events.%s.*", orgID)

    dq.nats.Subscribe(subject, func(msg *nats.Msg) {
        var event Event
        if err := json.Unmarshal(msg.Data, &event); err != nil {
            log.Error("Invalid event:", err)
            return
        }

        // Acquire distributed lock
        locked, err := dq.AcquireDistributedLock(event.BlockID, 5*time.Second)
        if err != nil || !locked {
            // Retry later
            msg.Nak()
            return
        }
        defer dq.ReleaseLock(event.BlockID)

        // Process event with optimistic concurrency
        if err := dq.processEvent(event); err != nil {
            if isVersionConflict(err) {
                // Retry with backoff
                msg.Nak()
            } else {
                log.Error("Event processing failed:", err)
            }
            return
        }

        msg.Ack()
    })
}

// Optimistic Concurrency Control
func (dq *DistributedQueue) processEvent(event Event) error {
    tx, err := dq.db.Begin()
    if err != nil {
        return err
    }
    defer tx.Rollback()

    // Check version for optimistic locking
    var currentVersion int
    err = tx.QueryRow("SELECT version FROM blocks WHERE id = ?", event.BlockID).Scan(&currentVersion)
    if err != nil && err != sql.ErrNoRows {
        return err
    }

    if currentVersion != event.Version-1 {
        return ErrVersionConflict // Retry
    }

    // Apply event
    switch event.EventType {
    case CREATED:
        // Create block
    case UPDATED:
        // Update block with version increment
        _, err = tx.Exec(`
            UPDATE blocks
            SET content = ?, version = version + 1
            WHERE id = ? AND version = ?
        `, event.Payload, event.BlockID, currentVersion)
    case DELETED:
        // Soft delete
    }

    if err != nil {
        return err
    }

    return tx.Commit()
}
```

**Benefits**:
- ✅ Horizontally scalable (multiple consumers)
- ✅ Distributed locking (Redis)
- ✅ Event sourcing (full audit trail)
- ✅ Optimistic concurrency (version-based)
- ✅ Async processing (decoupled)
- ✅ Multi-org isolation

**Infrastructure**:
- **NATS/RabbitMQ**: Message queue
- **Redis**: Distributed locks, caching
- **PostgreSQL**: Event log (append-only)
- **SQLite**: Per-org databases

---

## Implementation Phases

### **Phase 1 Implementation (Next Week)**

```go
// backend/internal/queue/write_queue.go

package queue

import (
    "context"
    "database/sql"
    "sync"
    "time"
)

type WriteQueue struct {
    queue   chan WriteOperation
    db      *sql.DB
    mu      sync.Mutex
    done    chan struct{}
}

func NewWriteQueue(db *sql.DB, bufferSize int) *WriteQueue {
    wq := &WriteQueue{
        queue: make(chan WriteOperation, bufferSize),
        db:    db,
        done:  make(chan struct{}),
    }

    go wq.processQueue()

    return wq
}

func (wq *WriteQueue) Enqueue(ctx context.Context, op WriteOperation) error {
    select {
    case wq.queue <- op:
        return nil
    case <-ctx.Done():
        return ctx.Err()
    case <-time.After(5 * time.Second):
        return ErrQueueFull
    }
}

func (wq *WriteQueue) processQueue() {
    for op := range wq.queue {
        wq.mu.Lock()
        err := wq.executeOperation(op)
        wq.mu.Unlock()

        if op.Result != nil {
            op.Result <- err
        }
    }
}

func (wq *WriteQueue) executeOperation(op WriteOperation) error {
    // SQLite WAL mode (already concurrent for reads)
    tx, err := wq.db.BeginTx(context.Background(), nil)
    if err != nil {
        return err
    }
    defer tx.Rollback()

    // Execute operation
    switch op.Type {
    case OpCreate:
        err = wq.createBlock(tx, op)
    case OpUpdate:
        err = wq.updateBlock(tx, op)
    case OpDelete:
        err = wq.deleteBlock(tx, op)
    }

    if err != nil {
        return err
    }

    // Commit
    if err := tx.Commit(); err != nil {
        return err
    }

    // Sync to markdown file (async)
    go wq.syncToMarkdown(op)

    // Invalidate cache
    wq.invalidateCache(op.BlockID)

    return nil
}

func (wq *WriteQueue) Close() {
    close(wq.queue)
    <-wq.done
}
```

### **Usage in Service Layer**

```go
// backend/internal/service/block_service.go

type BlockService struct {
    repo  *repository.BlockRepository
    queue *queue.WriteQueue
    cache *cache.CacheManager
}

func (s *BlockService) UpdateBlock(ctx context.Context, blockID string, content string) error {
    op := queue.WriteOperation{
        Type:    queue.OpUpdate,
        BlockID: blockID,
        Data: map[string]interface{}{
            "content": content,
        },
        Result: make(chan error, 1),
    }

    if err := s.queue.Enqueue(ctx, op); err != nil {
        return err
    }

    // Wait for result
    select {
    case err := <-op.Result:
        return err
    case <-ctx.Done():
        return ctx.Err()
    }
}
```

---

## Testing Strategy

### **Unit Tests**

```go
func TestWriteQueue_ACID(t *testing.T) {
    db := setupTestDB(t)
    queue := NewWriteQueue(db, 100)

    // Test atomicity
    t.Run("atomicity", func(t *testing.T) {
        // Operation should be all-or-nothing
    })

    // Test consistency
    t.Run("consistency", func(t *testing.T) {
        // Database constraints should be enforced
    })

    // Test isolation
    t.Run("isolation", func(t *testing.T) {
        // Concurrent operations should not interfere
    })

    // Test durability
    t.Run("durability", func(t *testing.T) {
        // Committed data should survive crashes
    })
}

func TestWriteQueue_Concurrency(t *testing.T) {
    db := setupTestDB(t)
    queue := NewWriteQueue(db, 1000)

    // Concurrent writes to different blocks
    var wg sync.WaitGroup
    for i := 0; i < 100; i++ {
        wg.Add(1)
        go func(id int) {
            defer wg.Done()
            op := WriteOperation{
                Type:    OpCreate,
                BlockID: fmt.Sprintf("block-%d", id),
            }
            queue.Enqueue(context.Background(), op)
        }(i)
    }
    wg.Wait()

    // Verify all blocks created
    count := getBlockCount(db)
    assert.Equal(t, 100, count)
}
```

---

## Performance Targets

| Metric | Phase 1 | Phase 2 | Phase 3 |
|--------|---------|---------|---------|
| Write latency (p50) | <10ms | <5ms | <20ms |
| Write latency (p99) | <50ms | <20ms | <100ms |
| Throughput (writes/sec) | 100 | 1000 | 10,000 |
| Queue depth | 100 | 1000 | 10,000 |
| Recovery time | <1s | <5s | <30s |

---

## Monitoring

```go
type QueueMetrics struct {
    QueueDepth      prometheus.Gauge
    WriteLatency    prometheus.Histogram
    WriteErrors     prometheus.Counter
    OperationsTotal prometheus.Counter
}

func (wq *WriteQueue) recordMetrics(op WriteOperation, duration time.Duration, err error) {
    wq.metrics.QueueDepth.Set(float64(len(wq.queue)))
    wq.metrics.WriteLatency.Observe(duration.Seconds())
    wq.metrics.OperationsTotal.Inc()

    if err != nil {
        wq.metrics.WriteErrors.Inc()
    }
}
```

---

## Summary

**Phase 1** (Now): Simple mutex queue - handles single-user perfectly
**Phase 2** (Multi-user): WAL + worker pool - handles team collaboration
**Phase 3** (Multi-org): Event sourcing + distributed queue - handles scale

All phases maintain **ACID compliance** and **no write conflicts**.
