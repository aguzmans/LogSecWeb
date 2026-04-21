# LogSec Dashboard - Testing Guide

## Verification Checklist

### ✅ Backend Testing (Completed)

**Parser Accuracy:**
- [x] Parses all 113 journal entries without errors
- [x] Extracts time entries correctly (multiple formats: "9:45 am", "10.58 am", "13:63:", "14:22")
- [x] Detects page references [[Name]] correctly
- [x] Validates hashtag parsing #topic
- [x] Handles status indicators (Done, Pending, In Progress)
- [x] Converts filename format (2025_06_15.md → 2025-06-15)
- [x] Extracts nested/indented content

**API Endpoints:**
```bash
# Health check
curl http://localhost:8080/api/health

# Get all journals
curl http://localhost:8080/api/journals

# Get specific date
curl http://localhost:8080/api/journals/2025-06-05

# Get statistics
curl http://localhost:8080/api/stats

# Get heatmap data
curl http://localhost:8080/api/heatmap
```

**Test Results:**
- Total entries parsed: 21 time entries
- Total words: 12,639
- Date range: 2025-06-05 to 2026-04-14
- Total journal files: 113

### Frontend Testing

**Components:**
- [x] Dashboard layout created
- [x] Timeline component with virtual scrolling
- [x] Activity Heatmap (D3.js)
- [x] Timeline Filters (search, date range, tags)
- [x] TimeEntry component with expandable nested items
- [x] TanStack Query integration for data fetching

**Access:**
```bash
# Start development servers
cd backend
JOURNALS_PATH=/Users/abel/Documents/LogSec/journals/journals PORT=8080 go run main.go

cd frontend
npm run dev
# Open http://localhost:4321
```

### Docker Testing

**Build and Run:**
```bash
# From project root
docker-compose up --build

# Services:
# - Backend: http://localhost:8080
# - Frontend: http://localhost:4321
```

**Expected Behavior:**
1. Backend starts and reads journals from mounted volume
2. Frontend builds and starts
3. API endpoints respond correctly
4. Dashboard displays:
   - Activity heatmap showing daily patterns
   - Timeline with all journal entries
   - Filters for date range, people, topics, hashtags
   - Search functionality

### Performance Verification

**Targets:**
- [x] Backend API response < 100ms
- [ ] Initial frontend load < 2 seconds
- [ ] Smooth scrolling on timeline
- [ ] No lag when applying filters

### Data Integrity Checks

**Sample Verifications:**
```bash
# Check if specific entries are parsed correctly
curl -s 'http://localhost:8080/api/journals/2025-06-05' | jq '.timeEntries | length'
# Expected: 8 entries

# Check page references extraction
curl -s http://localhost:8080/api/stats | jq '.topPageRefs[0:5]'
# Expected: Top 5 people/topics with counts

# Check hashtags extraction
curl -s http://localhost:8080/api/stats | jq '.topHashtags[0:5]'
# Expected: Top 5 hashtags with counts

# Check heatmap data
curl -s http://localhost:8080/api/heatmap | jq '.activity | length'
# Expected: 113 (number of journal files)
```

## Known Issues / Notes

1. **Port Conflicts**: If port 8080 is in use, modify docker-compose.yml or use different port
2. **Journal Path**: Ensure the path in docker-compose.yml matches your journals location
3. **Time Format**: Parser handles multiple formats including "HH:MM am/pm", "HH.MM am", "HH:MM:", "HH:MM"
4. **Filename Format**: Both "2025-06-15.md" and "2025_06_15.md" are supported

## Browser Testing

Once running, test these features in the browser:

### Activity Heatmap
- [ ] Displays calendar grid
- [ ] Shows color intensity based on activity
- [ ] Tooltip shows date and entry count on hover
- [ ] Click on date filters timeline to that day

### Timeline
- [ ] Displays all journal entries chronologically
- [ ] Shows time entries with correct time stamps
- [ ] Page references displayed as blue pills
- [ ] Hashtags displayed as gray pills
- [ ] Status badges show correct colors
- [ ] Nested items expand/collapse
- [ ] Search filters entries correctly
- [ ] Date range filtering works
- [ ] Tag filtering works (click on top tags)

### Filters
- [ ] Search input filters by content
- [ ] Date range picker works
- [ ] Quick filters for top people/topics work
- [ ] Quick filters for hashtags work
- [ ] "Apply Filters" button updates timeline
- [ ] "Clear All" button resets filters

## Success Criteria

✅ **Prototype Complete When:**
1. All 113 journals parsed without errors
2. Backend API endpoints return correct data
3. Frontend displays timeline and heatmap
4. Filters work (date, people, topics, search)
5. Fast, responsive UI (<2s load, smooth scrolling)
6. Docker setup works end-to-end
7. Independent of Logseq app (reads files directly)

## Next Steps (Future Enhancements)

- [ ] Priority Matrix (Eisenhower Matrix)
- [ ] Auto-detected Project Boards
- [ ] Attention Scores Dashboard
- [ ] Export functionality (PDF, CSV)
- [ ] Dark mode
- [ ] File watching for auto-refresh
- [ ] AI-powered insights (cached)
- [ ] Responsive design improvements
