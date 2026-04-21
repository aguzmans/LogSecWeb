# LogSec Dashboard - Quick Start Guide

## 🚀 Current Status

✅ **Backend Running:** http://localhost:3001
✅ **Frontend Running:** http://localhost:4321
✅ **Data Loaded:** 276 entries from 106 days

---

## 📱 Access the Dashboard

**Open in your browser:**
```
http://localhost:4321
```

**Refresh the page:** `Cmd + R` (Mac) or `Ctrl + R` (Windows)

---

## 🎯 What You'll See

### **Top Row (Takes most of screen)**
Two panels side-by-side:

#### **Left: Top 7 Core Tasks**
- Vertical list of 7 priority-ranked tasks
- Taller cards = higher priority
- Colors:
  - 🔴 **Red** = Critical (Priority 5)
  - 🟠 **Orange** = High (Priority 4)
  - 🔵 **Blue** = Medium (Priority 3)
  - ⚪ **Gray** = Low (Priority 1-2)
- Click any task to see full details

#### **Right: Eisenhower Matrix**
- 2×2 grid of task quadrants:
  - **Top-Left (Red):** DO First - Urgent & Important
  - **Top-Right (Blue):** Schedule - Not Urgent but Important
  - **Bottom-Left (Yellow):** Delegate - Urgent but Not Important
  - **Bottom-Right (Gray):** Eliminate - Not Urgent & Not Important
- Shows up to 8 tasks per quadrant
- Scroll within each quadrant if more tasks
- Click tasks to see details

### **Bottom Row (Collapsible)**
Two expandable sections:

#### **Timeline** (Open by default)
- Click header to collapse/expand
- All journal entries in chronological order
- Only shows dates with actual content
- Filters at top: search, date range, people, tags

#### **Activity Heatmap** (Collapsed by default)
- Click header to expand
- GitHub-style calendar showing activity
- Hover for details
- Click date to filter timeline

---

## ✅ Testing Checklist

### 1. **Test Core Tasks**
- [ ] See 7 colored cards in order
- [ ] Cards have different heights
- [ ] Click a card → modal opens with details
- [ ] Modal shows priority dots (1-5)
- [ ] Close modal (X or click outside)

### 2. **Test Priority Matrix**
- [ ] See 4 quadrants with tasks
- [ ] Scroll within quadrants if needed
- [ ] Click task → modal with details
- [ ] Verify urgent/important classification

### 3. **Test Timeline**
- [ ] Click "Full Timeline" header to collapse/expand
- [ ] Enter "ISO" in search, click "Apply Filters"
- [ ] Should show only ISO-related entries
- [ ] Click "Clear All" to reset
- [ ] Click a person name (e.g., "Georg"), click "Apply"
- [ ] Expand nested items (click ▶ arrows)

### 4. **Test Heatmap**
- [ ] Click "Activity Heatmap" header to expand
- [ ] Hover over colored squares → see tooltip
- [ ] Click a colored date square
- [ ] Timeline should filter to that date

### 5. **Test Responsiveness**
- [ ] Resize browser window
- [ ] Cards and matrix should adapt
- [ ] Try full screen (F11)
- [ ] Try half screen

---

## 🔧 How It Works

### **Task Classification (Auto-detected)**

**Marked as URGENT if contains:**
- Keywords: "urgent", "asap", "deadline", "blocking", "critical", "now"
- Status: "In Progress"
- Date: Within last 3 days

**Marked as IMPORTANT if contains:**
- Keywords: "ISO", "security", "kubernetes", "infrastructure", "backup", "compliance"
- People: Georg, Weiyong
- Hashtags: #security, #infrastructure, etc.

**Priority Score (1-5):**
- 5 = Urgent AND Important
- 4 = Urgent OR Important
- 3 = Medium (has status but not urgent/important)
- 2 = Low (status: Pending)
- 1 = Minimal

---

## 🎨 Layout Features

- ✅ **Full-screen responsive** - Uses all available space
- ✅ **Adaptive grid** - 2 columns on wide screens, 1 column on narrow
- ✅ **Scrollable sections** - Each component scrolls independently
- ✅ **Collapsible bottom** - Hide timeline/heatmap when not needed
- ✅ **No empty dates** - Only shows days with content
- ✅ **Compact header** - More space for tasks

---

## 🔄 To Restart Services

```bash
cd /Users/abel/Documents/LogSec/logsec-dashboard

# Use the startup script
./start.sh

# Or manually:
# Terminal 1 - Backend
cd backend
JOURNALS_PATH=/Users/abel/Documents/LogSec/journals/journals PORT=3001 ./main

# Terminal 2 - Frontend
cd frontend
npm run dev
```

**To stop:**
```bash
./stop.sh
```

---

## 🐛 Troubleshooting

**If you see blank cards or errors:**
1. Open browser console (F12)
2. Look for red error messages
3. Hard refresh: `Cmd + Shift + R`

**If backend not responding:**
```bash
curl http://localhost:3001/api/health
# Should return: {"service":"logsec-backend","status":"healthy"}
```

**If frontend not loading:**
```bash
curl http://localhost:4321
# Should return HTML with "LogSec Dashboard"
```

---

## 📊 Current Data

From your journals:
- **276 total entries**
- **106 days with content**
- **30 tasks detected**
- **Top people:** Georg (10), Abel (5), Bitwarden Secrets Manager (4)
- **Date range:** 2025-06-05 to 2026-04-14

---

## 🎯 Next Steps

Ready for:
1. **Adjust classification rules** - Tell me which keywords to prioritize
2. **Add more task patterns** - What phrases indicate work?
3. **Gemini AI integration** - Enhance task analysis with AI

**What would you like to adjust first?**
