package models

// TimeEntry represents a single time-stamped entry in a journal
type TimeEntry struct {
	Time        string   `json:"time"`        // e.g., "9:00 am"
	Content     string   `json:"content"`     // Main text content
	PageRefs    []string `json:"pageRefs"`    // [[Name]] references
	Hashtags    []string `json:"hashtags"`    // #topic tags
	Status      string   `json:"status"`      // Done, Pending, In Progress
	NestedItems []string `json:"nestedItems"` // Indented sub-items
}

// JournalEntry represents a complete journal file
type JournalEntry struct {
	Date        string       `json:"date"`        // YYYY-MM-DD
	FilePath    string       `json:"filePath"`    // Absolute path to file
	TimeEntries []TimeEntry  `json:"timeEntries"` // All time entries for this day
	AllPageRefs []string     `json:"allPageRefs"` // All page refs in file
	AllHashtags []string     `json:"allHashtags"` // All hashtags in file
	WordCount   int          `json:"wordCount"`   // Total words
	EntryCount  int          `json:"entryCount"`  // Number of time entries
}

// ActivityStats represents aggregated statistics for the heatmap
type ActivityStats struct {
	Date       string `json:"date"`       // YYYY-MM-DD
	EntryCount int    `json:"entryCount"` // Number of time entries
	WordCount  int    `json:"wordCount"`  // Total words
}

// FilterOptions represents query parameters for filtering journals
type FilterOptions struct {
	StartDate string   `form:"startDate"` // YYYY-MM-DD
	EndDate   string   `form:"endDate"`   // YYYY-MM-DD
	PageRefs  []string `form:"pageRefs"`  // Filter by page references
	Hashtags  []string `form:"hashtags"`  // Filter by hashtags
	Search    string   `form:"search"`    // Search text
}

// StatsResponse represents aggregated statistics response
type StatsResponse struct {
	TotalEntries    int                    `json:"totalEntries"`
	TotalWords      int                    `json:"totalWords"`
	DateRange       DateRange              `json:"dateRange"`
	TopPageRefs     []FrequencyItem        `json:"topPageRefs"`
	TopHashtags     []FrequencyItem        `json:"topHashtags"`
	ActivityByDate  []ActivityStats        `json:"activityByDate"`
	EntriesByDate   map[string]int         `json:"entriesByDate"`
}

// DateRange represents the range of journal dates
type DateRange struct {
	Start string `json:"start"` // YYYY-MM-DD
	End   string `json:"end"`   // YYYY-MM-DD
}

// FrequencyItem represents an item with its frequency count
type FrequencyItem struct {
	Name  string `json:"name"`
	Count int    `json:"count"`
}

// ParsedLine represents a single parsed line from markdown
type ParsedLine struct {
	Raw          string
	IndentLevel  int
	Time         string
	Content      string
	PageRefs     []string
	Hashtags     []string
	Status       string
	IsTimeEntry  bool
}
