# LogSec Dashboard

**A modern, high-performance web dashboard for Logseq journal analytics and work management**

> 🎯 **Current State**: Single-user local web app
> 🚀 **Future Vision**: Multi-org collaborative knowledge management platform
> 📁 **Source of Truth**: Logseq markdown files (100% compatible)

---

## Table of Contents

- [Overview](#overview)
- [Architecture](#architecture)
- [Tech Stack](#tech-stack)
- [Project Structure](#project-structure)
- [Reusable Components](#reusable-components)
- [Roadmap](#roadmap)
- [Getting Started](#getting-started)
- [Development](#development)
- [Performance](#performance)

---

## Overview

LogSec Dashboard is a **next-generation interface** for Logseq journals that provides:

- **📊 Visual Analytics**: Priority treemaps, activity heatmaps, Eisenhower matrices
- **🔍 Advanced Search**: Full-text search across all entries with filters
- **⚡ High Performance**: SQLite indexing with in-memory caching (1-5ms queries)
- **🎨 Logseq-Style UI**: Familiar formatting with `[[page refs]]`, `#hashtags`, nested lists
- **📝 Future Editing**: Block-level editing with keyboard shortcuts (roadmap)

**Philosophy**: Start simple, design for scale. Every component is built to work standalone today and scale to multi-org tomorrow.

---

## Architecture

### **Layered Architecture (Clean Architecture Principles)**

```
┌─────────────────────────────────────────────────────────────┐
│                     FRONTEND LAYER                          │
│  ┌──────────────┐  ┌──────────────┐  ┌──────────────┐     │
│  │   Astro      │  │    React     │  │   Tailwind   │     │
│  │   (SSG)      │  │ Components   │  │     CSS      │     │
│  └──────────────┘  └──────────────┘  └──────────────┘     │
└─────────────────────────────────────────────────────────────┘
                            ▲
                            │ HTTP/JSON
                            ▼
┌─────────────────────────────────────────────────────────────┐
│                      API LAYER (Go)                         │
│  ┌──────────────┐  ┌──────────────┐  ┌──────────────┐     │
│  │ REST         │  │  SSE Events  │  │   Auth       │     │
│  │ Handlers     │  │  (Future)    │  │  Middleware  │     │
│  └──────────────┘  └──────────────┘  └──────────────┘     │
└─────────────────────────────────────────────────────────────┘
                            ▲
                            │
                            ▼
┌─────────────────────────────────────────────────────────────┐
│                   SERVICE LAYER (Go)                        │
│  ┌──────────────┐  ┌──────────────┐  ┌──────────────┐     │
│  │  Block       │  │  Search      │  │  Analytics   │     │
│  │  Service     │  │  Service     │  │  Service     │     │
│  └──────────────┘  └──────────────┘  └──────────────┘     │
│  ┌──────────────┐  ┌──────────────┐  ┌──────────────┐     │
│  │  File        │  │  Cache       │  │  Sync        │     │
│  │  Watcher     │  │  Manager     │  │  Service     │     │
│  └──────────────┘  └──────────────┘  └──────────────┘     │
└─────────────────────────────────────────────────────────────┘
                            ▲
                            │
                            ▼
┌─────────────────────────────────────────────────────────────┐
│                 DATA ACCESS LAYER (Go)                      │
│  ┌──────────────┐  ┌──────────────┐  ┌──────────────┐     │
│  │  Block       │  │  Page        │  │  PageRef     │     │
│  │  Repository  │  │  Repository  │  │  Repository  │     │
│  └──────────────┘  └──────────────┘  └──────────────┘     │
│  ┌──────────────┐  ┌──────────────┐  ┌──────────────┐     │
│  │  Query       │  │  Transaction │  │  Migration   │     │
│  │  Builder     │  │  Manager     │  │  Manager     │     │
│  └──────────────┘  └──────────────┘  └──────────────┘     │
└─────────────────────────────────────────────────────────────┘
                            ▲
                            │
                            ▼
┌─────────────────────────────────────────────────────────────┐
│                   STORAGE LAYER                             │
│  ┌────────────────────────────────────────────────────┐    │
│  │              SQLite Database                       │    │
│  │  ┌──────────┐ ┌──────────┐ ┌──────────┐          │    │
│  │  │  blocks  │ │  pages   │ │page_refs │          │    │
│  │  └──────────┘ └──────────┘ └──────────┘          │    │
│  │  ┌──────────┐ ┌──────────┐ ┌──────────┐          │    │
│  │  │hashtags  │ │  users   │ │   orgs   │          │    │
│  │  └──────────┘ └──────────┘ └──────────┘          │    │
│  └────────────────────────────────────────────────────┘    │
│  ┌────────────────────────────────────────────────────┐    │
│  │           In-Memory Cache (Go maps)                │    │
│  │  • Block cache: map[uuid]Block                     │    │
│  │  • Ref index:   map[ref][]uuid                     │    │
│  │  • Date index:  map[date][]uuid                    │    │
│  └────────────────────────────────────────────────────┘    │
│  ┌────────────────────────────────────────────────────┐    │
│  │         Markdown Files (Source of Truth)           │    │
│  │         /journals/journals/*.md                    │    │
│  └────────────────────────────────────────────────────┘    │
└─────────────────────────────────────────────────────────────┘
```

### **Data Flow**

#### **Startup Flow**
```
1. App starts → Initialize SQLite database
2. Check if DB is empty → Parse all .md files (one-time)
3. Build in-memory indexes from SQLite data
4. Start file watcher for incremental updates
5. Start HTTP server
```

#### **Query Flow**
```
API Request
  ↓
Handler validates & extracts params
  ↓
Service layer applies business logic
  ↓
Repository queries in-memory cache (1-5ms)
  ↓
If cache miss → Query SQLite → Update cache
  ↓
Return JSON response
```

#### **File Update Flow**
```
File watcher detects .md change
  ↓
Parser extracts blocks with hierarchy
  ↓
Transaction updates SQLite
  ↓
Cache manager invalidates affected entries
  ↓
Rebuild affected indexes
  ↓
(Future) SSE event notifies connected clients OR
         Clients poll /api/journals?since={timestamp}
```

---

## Tech Stack

### **Backend (Go 1.22+)**

| Component | Technology | Purpose |
|-----------|-----------|---------|
| **Web Framework** | Gin | Fast HTTP routing, middleware |
| **Database** | SQLite + mattn/go-sqlite3 | Embedded database, ACID transactions |
| **Parsing** | Custom regex + AST builder | Logseq markdown → structured data |
| **File Watching** | fsnotify | Detect .md file changes |
| **Caching** | sync.Map + RWMutex | Thread-safe in-memory indexes |
| **Logging** | zerolog | Structured logging |
| **Testing** | testify/assert | Unit & integration tests |

### **Frontend (TypeScript + React)**

| Component | Technology | Purpose |
|-----------|-----------|---------|
| **Framework** | Astro 6.x | Static site generation, fast builds |
| **UI Library** | React 18+ | Component-based UI |
| **Styling** | Tailwind CSS v4 | Utility-first CSS, Logseq-compatible |
| **Data Fetching** | TanStack Query v5 | Server state management, caching |
| **Charts** | Recharts + D3.js v7 | Treemaps, heatmaps, matrices |
| **Testing** | Vitest + Testing Library | Component & integration tests |

### **DevOps**

| Tool | Purpose |
|------|---------|
| Docker | Containerization |
| Docker Compose | Local development orchestration |
| GitHub Actions | CI/CD pipeline |
| Air | Go hot reload (dev) |

---

## Project Structure

```
logsec-dashboard/
│
├── backend/                    # Go backend service
│   ├── cmd/
│   │   └── server/
│   │       └── main.go        # Entry point
│   │
│   ├── internal/              # Private application code
│   │   ├── domain/            # Domain models (entities)
│   │   │   ├── block.go
│   │   │   ├── page.go
│   │   │   ├── user.go       # Future: multi-user
│   │   │   └── org.go        # Future: multi-org
│   │   │
│   │   ├── repository/        # Data access layer
│   │   │   ├── block_repo.go
│   │   │   ├── page_repo.go
│   │   │   ├── pageref_repo.go
│   │   │   └── base_repo.go   # Shared query builder
│   │   │
│   │   ├── service/           # Business logic layer
│   │   │   ├── block_service.go
│   │   │   ├── search_service.go
│   │   │   ├── analytics_service.go
│   │   │   ├── cache_service.go
│   │   │   └── file_watcher_service.go
│   │   │
│   │   ├── handler/           # HTTP handlers (API layer)
│   │   │   ├── journal_handler.go
│   │   │   ├── search_handler.go
│   │   │   ├── stats_handler.go
│   │   │   └── health_handler.go
│   │   │
│   │   ├── middleware/        # HTTP middleware
│   │   │   ├── auth.go       # Future: JWT auth
│   │   │   ├── cors.go
│   │   │   ├── logger.go
│   │   │   └── rate_limit.go  # Future: rate limiting
│   │   │
│   │   └── database/          # Database layer
│   │       ├── sqlite.go      # SQLite connection & config
│   │       ├── migrations/    # SQL migration files
│   │       │   ├── 001_init.sql
│   │       │   ├── 002_add_users.sql      # Future
│   │       │   └── 003_add_orgs.sql       # Future
│   │       └── cache.go       # In-memory cache manager
│   │
│   ├── parser/                # Logseq markdown parser
│   │   ├── logseq.go         # Main parser
│   │   ├── hierarchy.go      # Nested list builder
│   │   ├── inline.go         # Inline element parser
│   │   └── properties.go     # Block properties parser
│   │
│   ├── models/                # API request/response models
│   │   ├── request.go
│   │   └── response.go
│   │
│   ├── pkg/                   # Public libraries (reusable)
│   │   ├── logger/
│   │   ├── config/
│   │   └── utils/
│   │
│   ├── go.mod
│   ├── go.sum
│   └── Dockerfile
│
├── frontend/                  # Astro + React frontend
│   ├── src/
│   │   ├── components/        # React components
│   │   │   ├── ui/           # Base UI components (reusable)
│   │   │   │   ├── Button.tsx
│   │   │   │   ├── Input.tsx
│   │   │   │   ├── Card.tsx
│   │   │   │   └── Modal.tsx
│   │   │   │
│   │   │   ├── blocks/       # Block-level components
│   │   │   │   ├── Block.tsx           # Single block
│   │   │   │   ├── BlockList.tsx       # List of blocks
│   │   │   │   ├── BlockEditor.tsx     # Future: inline editing
│   │   │   │   └── NestedBlock.tsx     # Nested/indented blocks
│   │   │   │
│   │   │   ├── inline/       # Inline element components
│   │   │   │   ├── PageRef.tsx         # [[page]]
│   │   │   │   ├── Hashtag.tsx         # #tag
│   │   │   │   ├── BlockRef.tsx        # ((uuid))
│   │   │   │   └── InlineCode.tsx      # `code`
│   │   │   │
│   │   │   └── dashboard/    # Dashboard views
│   │   │       ├── Dashboard.tsx       # Main layout
│   │   │       ├── TreemapView.tsx     # Priority treemap
│   │   │       ├── PriorityMatrix.tsx  # Eisenhower matrix
│   │   │       ├── Timeline.tsx        # Full timeline
│   │   │       ├── ActivityHeatmap.tsx # Calendar heatmap
│   │   │       └── SearchBar.tsx       # Search component
│   │   │
│   │   ├── lib/              # Utilities & helpers
│   │   │   ├── api.ts        # API client
│   │   │   ├── taskAnalyzer.ts
│   │   │   ├── dateUtils.ts
│   │   │   └── queryClient.ts
│   │   │
│   │   ├── hooks/            # Custom React hooks
│   │   │   ├── useBlocks.ts
│   │   │   ├── useSearch.ts
│   │   │   └── useKeyboard.ts  # Future: keyboard shortcuts
│   │   │
│   │   ├── styles/           # Global styles
│   │   │   ├── global.css
│   │   │   ├── logseq-theme.css  # Logseq-compatible CSS vars
│   │   │   └── tailwind.css
│   │   │
│   │   ├── layouts/          # Astro layouts
│   │   │   └── Layout.astro
│   │   │
│   │   └── pages/            # Astro pages
│   │       └── index.astro
│   │
│   ├── public/
│   ├── package.json
│   ├── tsconfig.json
│   ├── tailwind.config.ts
│   └── Dockerfile
│
├── docker-compose.yml         # Local development setup
├── .env.example              # Environment variables template
├── Makefile                  # Build & dev commands
└── README.md                 # This file
```

---

## Reusable Components

### **Backend Modules (Go)**

#### **1. Repository Pattern (Data Access)**

**Base Repository** - Shared query building & caching
```go
type BaseRepository struct {
    db    *sql.DB
    cache *CacheManager
}

func (r *BaseRepository) WithCache(key string, ttl time.Duration, fn func() (interface{}, error)) (interface{}, error)
func (r *BaseRepository) InvalidateCache(pattern string)
```

**Specialized Repositories**
- `BlockRepository` - CRUD for blocks, hierarchy queries
- `PageRepository` - Page-level operations
- `PageRefRepository` - Reference graph queries
- `HashtagRepository` - Tag-based filtering

#### **2. Service Layer (Business Logic)**

**Design Principle**: Each service is **stateless** and **testable**

```go
type BlockService interface {
    GetBlockByID(ctx context.Context, uuid string) (*Block, error)
    GetBlocksByPage(ctx context.Context, pageID string) ([]*Block, error)
    GetBlocksWithChildren(ctx context.Context, uuid string) ([]*Block, error)
    SearchBlocks(ctx context.Context, query string, filters SearchFilters) ([]*Block, error)
}
```

**Services**:
- `BlockService` - Block operations
- `SearchService` - Full-text search + filtering
- `AnalyticsService` - Statistics, aggregations
- `FileWatcherService` - Monitor .md file changes
- `CacheService` - Manage in-memory indexes
- `SyncService` (Future) - Multi-device sync

#### **3. Parser Modules**

**Composable Parsers**:
- `HierarchyParser` - Build parent-child tree from indentation
- `InlineParser` - Parse `[[refs]]`, `#tags`, `((block-refs))`
- `PropertiesParser` - Extract block properties
- `MarkdownParser` - Parse bold, italic, code, links

### **Frontend Components (React)**

#### **1. Block Components (Hierarchical Rendering)**

**Core Components**:
```tsx
<Block
  uuid={string}
  content={string}
  level={number}
  collapsed={boolean}
  onEdit={(newContent) => void}  // Future
/>

<NestedBlock
  block={Block}
  depth={number}
  maxDepth={number}
/>

<BlockList
  blocks={Block[]}
  virtualized={boolean}
  onReorder={(from, to) => void}  // Future
/>
```

#### **2. Inline Components (Text Formatting)**

**Reusable Inline Elements**:
```tsx
<PageRef name={string} onClick={(name) => void} />
<Hashtag tag={string} onClick={(tag) => void} />
<BlockRef uuid={string} />
<InlineCode code={string} />
```

#### **3. Dashboard Components (Analytics)**

**Visualization Components**:
```tsx
<TreemapView tasks={Task[]} onTaskSelect={(task) => void} />
<PriorityMatrix tasks={Task[]} quadrant="urgent-important" />
<ActivityHeatmap data={HeatmapData} onDateClick={(date) => void} />
<Timeline entries={Entry[]} filters={FilterOptions} />
```

#### **4. Shared UI Components**

**Design System** (Tailwind + CSS Variables):
```tsx
<Button variant="primary" | "secondary" | "ghost" />
<Input placeholder={string} value={string} onChange={fn} />
<Card title={string} actions={ReactNode} />
<Modal open={boolean} onClose={fn} />
<Dropdown items={Item[]} onSelect={fn} />
```

---

## Roadmap

### **Phase 1: Single-User Foundation** ✅ *Current Focus*

**Goal**: Best-in-class single-user analytics dashboard

**Deliverables**:
- [x] Basic dashboard with treemap, matrix, timeline, heatmap
- [x] Search with filters (text, date range, tags, people)
- [ ] **SQLite database with in-memory caching** ← *Next*
- [ ] Nested list parsing and hierarchical rendering
- [ ] Logseq-style CSS formatting
- [ ] File watcher for auto-refresh
- [ ] Performance: <10ms queries, <2s startup

**Timeline**: 2-3 weeks
**Status**: 60% complete

---

### **Phase 2: Editing & Interaction** 🚧 *Q2 2026*

**Goal**: Make dashboard a viable Logseq alternative for daily use

**Features**:
- [ ] **Inline block editing** (click to edit content)
- [ ] **Create/delete blocks** (Enter/Backspace)
- [ ] **Indent/outdent** (Tab/Shift+Tab)
- [ ] **Keyboard navigation** (Arrow keys, shortcuts)
- [ ] **Drag & drop reordering**
- [ ] **Auto-save** to markdown files
- [ ] **Undo/redo** (local history)
- [ ] **Block references** `((uuid))` support
- [ ] **TODO/DONE** markers and filtering

**Technical Requirements**:
- Bidirectional sync: DB ↔ Markdown files
- Conflict detection for concurrent edits
- Transaction log for undo/redo

**Timeline**: 4-6 weeks
**Status**: Not started

---

### **Phase 3: Multi-User (Single Org)** 📅 *Q3 2026*

**Goal**: Team collaboration within one organization

**Architecture Changes**:
```
BEFORE (Phase 1-2):
└── logsec.db (single user, all data)

AFTER (Phase 3):
├── org.db (organization metadata, user management)
└── users/
    ├── user_123.db (Abel's journal)
    ├── user_456.db (Georg's journal)
    └── shared.db (shared pages & blocks)
```

**Features**:
- [ ] **User authentication** (JWT-based)
- [ ] **Role-based access control** (Admin, Editor, Viewer)
- [ ] **Shared pages** (org-wide knowledge base)
- [ ] **Private journals** (per-user, encrypted)
- [ ] **@mentions** and notifications
- [ ] **Activity feed** (who edited what)
- [ ] **Collaborative editing** (conflict resolution)
- [ ] **Live updates** (REST polling or SSE for real-time changes)

**Database Schema**:
```sql
-- org.db
CREATE TABLE orgs (
    id UUID PRIMARY KEY,
    name TEXT,
    created_at TIMESTAMP
);

CREATE TABLE users (
    id UUID PRIMARY KEY,
    org_id UUID REFERENCES orgs(id),
    email TEXT UNIQUE,
    role TEXT CHECK(role IN ('admin', 'editor', 'viewer')),
    db_path TEXT  -- Path to user's personal SQLite
);

CREATE TABLE shared_pages (
    id UUID PRIMARY KEY,
    org_id UUID,
    title TEXT,
    created_by UUID REFERENCES users(id),
    permissions JSONB  -- {"read": ["all"], "write": ["user_123"]}
);
```

**Timeline**: 6-8 weeks
**Status**: Design phase

---

### **Phase 4: Multi-Org Platform** 🔮 *Q4 2026*

**Goal**: SaaS platform for multiple organizations

**Architecture**:
```
logsec-platform/
├── central.db              # All orgs, users, billing
├── orgs/
│   ├── org_abc/
│   │   ├── org.db         # Org metadata
│   │   └── users/
│   │       ├── user_1.db
│   │       └── user_2.db
│   │
│   └── org_xyz/
│       ├── org.db
│       └── users/
│           └── user_3.db
│
└── shared/
    └── templates.db        # Public templates
```

**Features**:
- [ ] **Org creation & management**
- [ ] **Billing & subscriptions** (Stripe integration)
- [ ] **Usage analytics** (per org)
- [ ] **Data isolation** (strict multi-tenancy)
- [ ] **Backup & restore**
- [ ] **Admin dashboard**
- [ ] **Template marketplace**
- [ ] **API for integrations**
- [ ] **Mobile app** (React Native)

**Scaling Considerations**:
- Database sharding (per org)
- CDN for static assets
- Redis for session management
- Message queue for async tasks (RabbitMQ/NATS)
- Kubernetes for orchestration

**Timeline**: 8-12 weeks
**Status**: Vision phase

---

## Getting Started

### **Prerequisites**

- Go 1.22+ ([install](https://go.dev/doc/install))
- Node.js 20+ ([install](https://nodejs.org/))
- Docker & Docker Compose ([install](https://docs.docker.com/get-docker/))

### **Quick Start (Docker)**

```bash
# Clone the repository
git clone https://github.com/yourusername/logsec-dashboard.git
cd logsec-dashboard

# Copy environment variables
cp .env.example .env

# Edit .env and set your journals path
# JOURNALS_PATH=/Users/abel/Documents/LogSec/journals/journals

# Start services
docker-compose up

# Access dashboard at http://localhost:4321
# Backend API at http://localhost:3001
```

### **Local Development (No Docker)**

#### **Backend**

```bash
cd backend

# Install dependencies
go mod download

# Set journals path
export JOURNALS_PATH=/Users/abel/Documents/LogSec/journals/journals

# Run migrations (future)
# go run cmd/server/main.go migrate

# Start server
go run main.go

# Or use hot reload
# air
```

#### **Frontend**

```bash
cd frontend

# Install dependencies
npm install

# Set backend URL
echo "PUBLIC_API_URL=http://localhost:3001/api" > .env

# Start dev server
npm run dev

# Access at http://localhost:4321
```

---

## Development

### **Makefile Commands** (Future)

```bash
# Backend
make backend-build       # Build Go binary
make backend-test        # Run tests
make backend-migrate     # Run database migrations
make backend-dev         # Start with hot reload

# Frontend
make frontend-dev        # Start Astro dev server
make frontend-build      # Build for production
make frontend-test       # Run tests

# Database
make db-reset            # Drop and recreate database
make db-seed             # Seed with sample data

# Full Stack
make dev                 # Start backend + frontend
make build               # Build both services
make test                # Run all tests
make clean               # Clean build artifacts
```

### **Current Startup Scripts**

```bash
# Start both services
./start.sh

# Stop both services
./stop.sh
```

---

## Performance

### **Current Benchmarks**

| Operation | Current | Target (Phase 1) |
|-----------|---------|------------------|
| Startup time | ~5s | <2s |
| Query (file parse) | ~50-100ms | <10ms |
| Search | ~200ms | <50ms |
| Dashboard render | ~300ms | <500ms |

### **After SQLite Implementation**

| Operation | Expected |
|-----------|----------|
| Startup time | <1s |
| Query (cached) | 1-5ms |
| Query (uncached) | 5-10ms |
| Search (indexed) | <50ms |

---

## Environment Variables

```bash
# Backend (.env)
JOURNALS_PATH=/path/to/journals     # Path to Logseq markdown files
DB_PATH=./logsec.db                # SQLite database file
PORT=3001                          # API server port
LOG_LEVEL=info                     # debug|info|warn|error
CACHE_TTL=300                      # Cache TTL in seconds

# Future: Multi-user
# JWT_SECRET=your-secret-key
# JWT_EXPIRY=24h
# ENABLE_AUTH=false

# Frontend (.env)
PUBLIC_API_URL=http://localhost:3001/api
```

---

## License

MIT License - see [LICENSE.md](LICENSE.md)

---

## Acknowledgments

- **Logseq** - Inspiration and markdown format compatibility
- **DataScript** - Architecture insights for in-memory databases
- **Astro** - Modern static site generation
- **Tailwind CSS** - Utility-first styling

---

**Built with ❤️ for the Logseq community**
