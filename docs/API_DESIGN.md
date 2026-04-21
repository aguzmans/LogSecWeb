# API Design - REST-First Approach

## Philosophy: Start Simple, Scale Smart

LogSec Dashboard follows a **REST-first** architecture. We only add complexity when it's actually needed.

---

## Phase 1-2: Pure REST (Current)

### **Why REST?**

✅ **Simple** - Standard HTTP verbs (GET, POST, PUT, DELETE)
✅ **Stateless** - No connection management overhead
✅ **Well-understood** - Every developer knows REST
✅ **Easy to test** - curl, Postman, browser
✅ **Works everywhere** - No special protocols or proxies
✅ **Cacheable** - HTTP caching built-in

### **API Endpoints**

```
# Read Operations (GET)
GET  /api/health                    # Health check
GET  /api/journals                  # List all journals with filters
GET  /api/journals/:date            # Get specific journal by date
GET  /api/blocks/:uuid              # Get block by UUID (future)
GET  /api/stats                     # Aggregated statistics
GET  /api/heatmap                   # Activity heatmap data
GET  /api/search?q={query}          # Full-text search (future)

# Write Operations (POST/PUT/DELETE) - Phase 2
POST   /api/blocks                  # Create new block
PUT    /api/blocks/:uuid            # Update block content
DELETE /api/blocks/:uuid            # Delete block
PATCH  /api/blocks/:uuid/move       # Move block (change parent/order)

# Filters (Query Parameters)
?startDate=2025-01-01               # Filter by date range
&endDate=2025-12-31
&pageRefs=Georg,Augustine           # Filter by page references
&hashtags=work,project              # Filter by hashtags
&search=meeting                     # Full-text search
```

### **Response Format**

**Success Response:**
```json
{
  "journals": [...],
  "total": 113,
  "page": 1,
  "perPage": 50
}
```

**Error Response:**
```json
{
  "error": "Invalid date format",
  "code": "INVALID_DATE",
  "details": {
    "field": "startDate",
    "expected": "YYYY-MM-DD"
  }
}
```

### **HTTP Status Codes**

```
200 OK                  # Success
201 Created             # Resource created
204 No Content          # Success with no response body
400 Bad Request         # Invalid input
404 Not Found           # Resource doesn't exist
409 Conflict            # Version conflict (optimistic locking)
422 Unprocessable       # Validation error
500 Internal Error      # Server error
```

---

## Phase 2: REST + Polling (Optional Live Updates)

### **Problem: How to get live updates?**

**Scenario**: User A edits a block. How does User B see the change?

### **Solution 1: Client-Side Polling** ⭐ **Recommended**

**How it works:**
```tsx
// Frontend - React Query automatic polling
const { data } = useQuery({
  queryKey: ['journals'],
  queryFn: fetchJournals,
  refetchInterval: 30000,  // Poll every 30 seconds
  refetchOnWindowFocus: true,
});
```

**Pros:**
- ✅ Simple (no server changes needed)
- ✅ Works with existing REST API
- ✅ Automatic with React Query
- ✅ Configurable interval

**Cons:**
- ❌ Slight delay (up to 30s)
- ❌ Wasteful if no changes

**When to use:** Single-user or small teams (Phase 1-2)

---

### **Solution 2: Incremental Sync API** ⭐⭐ **Better**

**Add endpoint for changes since timestamp:**
```
GET /api/journals/changes?since={unix_timestamp}
```

**Response:**
```json
{
  "changes": [
    {
      "type": "updated",
      "blockId": "uuid-123",
      "content": "New content",
      "updatedAt": 1736289600
    }
  ],
  "latestTimestamp": 1736289700
}
```

**Frontend:**
```tsx
// Poll for changes, not entire dataset
const lastSync = useRef(Date.now() / 1000);

useQuery({
  queryKey: ['changes', lastSync.current],
  queryFn: () => fetchChanges(lastSync.current),
  refetchInterval: 5000,  // Poll every 5s
  onSuccess: (data) => {
    lastSync.current = data.latestTimestamp;
    // Merge changes into local state
  }
});
```

**Pros:**
- ✅ Efficient (only sends changes)
- ✅ Fast (5s polling acceptable)
- ✅ Still simple REST

**Cons:**
- ❌ Requires backend tracking of changes
- ❌ Still has slight delay

**When to use:** Multi-user (Phase 3)

---

## Phase 3: REST + SSE (Real-Time Updates)

### **Problem: Polling feels slow for collaborative editing**

### **Solution: Server-Sent Events (SSE)** ⭐⭐⭐ **Best for Real-Time**

**Backend (Go):**
```go
// Stream updates to client
func (h *Handler) StreamUpdates(c *gin.Context) {
    c.Header("Content-Type", "text/event-stream")
    c.Header("Cache-Control", "no-cache")
    c.Header("Connection", "keep-alive")

    // Create event channel for this client
    clientID := uuid.New().String()
    eventChan := h.eventBus.Subscribe(clientID)
    defer h.eventBus.Unsubscribe(clientID)

    // Stream events
    c.Stream(func(w io.Writer) bool {
        if event, ok := <-eventChan; ok {
            c.SSEvent("message", event)
            return true
        }
        return false
    })
}

// When a block is updated
func (s *BlockService) UpdateBlock(ctx context.Context, block *Block) error {
    // Update database
    if err := s.repo.Update(block); err != nil {
        return err
    }

    // Publish event to all connected clients
    s.eventBus.Publish(Event{
        Type: "block.updated",
        Data: block,
    })

    return nil
}
```

**Frontend:**
```tsx
// Connect to SSE stream
useEffect(() => {
  const eventSource = new EventSource('/api/events');

  eventSource.onmessage = (event) => {
    const data = JSON.parse(event.data);

    // Update React Query cache
    queryClient.invalidateQueries(['journals']);
  };

  eventSource.onerror = () => {
    // Auto-reconnects by default
    console.log('SSE connection error');
  };

  return () => eventSource.close();
}, []);
```

**Pros:**
- ✅ Real-time updates (instant)
- ✅ Simpler than WebSockets
- ✅ Built on HTTP (works through proxies)
- ✅ Auto-reconnect in browsers
- ✅ One-way is enough (server → client)

**Cons:**
- ❌ One-way only (but that's all we need!)
- ❌ Requires persistent connections

**When to use:** Multi-user with real-time requirements (Phase 3+)

---

## Alternative: gRPC (Future - Phase 4)

### **When to Consider gRPC**

Only if you have:
- ✅ High-performance requirements (100k+ requests/sec)
- ✅ Strong typing needs (Protobuf schemas)
- ✅ Microservices architecture
- ✅ Internal APIs (not public-facing)

### **gRPC Example:**

```protobuf
// api.proto
service BlockService {
  // Unary RPC (like REST)
  rpc GetBlock (GetBlockRequest) returns (Block);
  rpc UpdateBlock (UpdateBlockRequest) returns (Block);

  // Server streaming (like SSE)
  rpc WatchChanges (WatchRequest) returns (stream ChangeEvent);
}

message Block {
  string uuid = 1;
  string content = 2;
  int64 updated_at = 3;
}
```

**Pros:**
- ✅ Fast (binary protocol)
- ✅ Strong types (Protobuf)
- ✅ Built-in streaming
- ✅ Code generation

**Cons:**
- ❌ Complex setup
- ❌ Requires Protobuf definitions
- ❌ Browser support needs grpc-web proxy
- ❌ Harder to debug than REST

**When to use:** Internal microservices, high-performance needs (Phase 4)

---

## Why NOT WebSockets?

### **WebSockets are overkill for LogSec**

WebSockets are designed for:
- 🎮 Real-time multiplayer games
- 💬 Chat applications
- 📊 Live trading dashboards
- 🎵 Collaborative audio/video editing

**LogSec is NOT:**
- ❌ A chat app (async editing is fine)
- ❌ A game (low latency not critical)
- ❌ Multi-cursor editor (don't need instant updates)

**WebSockets add complexity:**
- ❌ Connection management (reconnect logic)
- ❌ Stateful (harder to scale horizontally)
- ❌ Load balancer sticky sessions required
- ❌ Heartbeat/ping-pong for keep-alive
- ❌ Binary protocol (harder to debug)

**SSE is better for our use case:**
- ✅ One-way is enough (server → client)
- ✅ Simpler protocol (HTTP-based)
- ✅ Auto-reconnect
- ✅ Works through proxies
- ✅ Easier to debug

---

## Decision Matrix

| Feature | REST | REST + Polling | REST + SSE | gRPC | WebSockets |
|---------|------|----------------|------------|------|------------|
| **Complexity** | ⭐ Low | ⭐⭐ Medium | ⭐⭐⭐ High | ⭐⭐⭐⭐ Very High | ⭐⭐⭐⭐ Very High |
| **Real-time** | ❌ No | ⚠️ Delayed | ✅ Yes | ✅ Yes | ✅ Yes |
| **Stateless** | ✅ Yes | ✅ Yes | ❌ No | ❌ No | ❌ No |
| **Browser Support** | ✅ All | ✅ All | ✅ All | ⚠️ Proxy | ✅ All |
| **Debugging** | ✅ Easy | ✅ Easy | ⚠️ Medium | ❌ Hard | ❌ Hard |
| **Scalability** | ✅ Excellent | ✅ Excellent | ⚠️ Good | ✅ Excellent | ⚠️ Complex |

---

## Recommended Timeline

```
Phase 1 (Now):        REST only
                      ↓
Phase 2 (Q2 2026):    REST + file watcher
                      Optional: Client polling (30s interval)
                      ↓
Phase 3 (Q3 2026):    REST + SSE (if real-time needed)
                      OR REST + polling (if 5s delay OK)
                      ↓
Phase 4 (Q4 2026):    Consider gRPC for microservices
                      Keep REST for public API
```

---

## Implementation Guide

### **Phase 1: REST Only**

**Backend:**
```go
// handlers/journal_handler.go
func (h *JournalHandler) GetAll(c *gin.Context) {
    var filters FilterOptions
    if err := c.ShouldBindQuery(&filters); err != nil {
        c.JSON(400, gin.H{"error": "Invalid filters"})
        return
    }

    journals, err := h.service.GetAll(filters)
    if err != nil {
        c.JSON(500, gin.H{"error": err.Error()})
        return
    }

    c.JSON(200, gin.H{
        "journals": journals,
        "total": len(journals),
    })
}
```

**Frontend:**
```tsx
// lib/api.ts
export async function fetchJournals(filters: FilterOptions) {
  const params = new URLSearchParams();
  if (filters.startDate) params.set('startDate', filters.startDate);
  if (filters.endDate) params.set('endDate', filters.endDate);

  const res = await fetch(`${API_URL}/journals?${params}`);
  if (!res.ok) throw new Error('Failed to fetch');
  return res.json();
}

// components/Dashboard.tsx
const { data, isLoading } = useQuery({
  queryKey: ['journals', filters],
  queryFn: () => fetchJournals(filters),
});
```

**That's it! Simple and works great.**

---

## Summary

✅ **Phase 1-2**: Use REST. It's perfect.
✅ **Phase 3**: Add SSE if you need real-time. Polling if not.
❌ **Don't use WebSockets** - they're overkill
❌ **Don't use gRPC yet** - save for when you actually need it

**Keep it simple. Add complexity only when proven necessary.**
