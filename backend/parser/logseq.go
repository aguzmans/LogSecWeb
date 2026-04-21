package parser

import (
	"bufio"
	"logsec-backend/models"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
)

var (
	// Regex patterns for Logseq markdown parsing
	// Matches: "9:45 am", "10.58 am", "12:00 pm", "13:63:", "14:22"
	timePattern       = regexp.MustCompile(`^-\s+(\d{1,2}[:.]\d{2}(?:\s?[ap]m|:)?)`)
	pageRefPattern    = regexp.MustCompile(`\[\[([^\]]+)\]\]`)
	markdownLinkPattern = regexp.MustCompile(`\[@([^\]]+)\]\([^)]+\)`) // [@Name](url) format
	hashtagPattern    = regexp.MustCompile(`#([a-zA-Z][a-zA-Z0-9_-]*)`)
	statusPattern     = regexp.MustCompile(`\((Done|Pending|In Progress)\)`)
)

// LogseqParser handles parsing of Logseq markdown files
type LogseqParser struct {
	journalsPath string
}

// NewLogseqParser creates a new parser instance
func NewLogseqParser(journalsPath string) *LogseqParser {
	return &LogseqParser{
		journalsPath: journalsPath,
	}
}

// ParseAllJournals reads and parses all journal files in the directory
func (p *LogseqParser) ParseAllJournals() ([]models.JournalEntry, error) {
	files, err := filepath.Glob(filepath.Join(p.journalsPath, "*.md"))
	if err != nil {
		return nil, err
	}

	var journals []models.JournalEntry
	for _, file := range files {
		journal, err := p.ParseJournalFile(file)
		if err != nil {
			// Skip files that can't be parsed
			continue
		}
		journals = append(journals, journal)
	}

	// Sort by date (newest first)
	sort.Slice(journals, func(i, j int) bool {
		return journals[i].Date > journals[j].Date
	})

	return journals, nil
}

// ParseJournalFile parses a single journal markdown file
func (p *LogseqParser) ParseJournalFile(filePath string) (models.JournalEntry, error) {
	file, err := os.Open(filePath)
	if err != nil {
		return models.JournalEntry{}, err
	}
	defer file.Close()

	// Extract date from filename (e.g., "2025-06-15.md" or "2025_06_15.md")
	filename := filepath.Base(filePath)
	date := strings.TrimSuffix(filename, ".md")
	// Convert underscores to hyphens for consistent date format
	date = strings.ReplaceAll(date, "_", "-")

	journal := models.JournalEntry{
		Date:        date,
		FilePath:    filePath,
		TimeEntries: []models.TimeEntry{},
		AllPageRefs: []string{},
		AllHashtags: []string{},
	}

	scanner := bufio.NewScanner(file)
	var currentEntry *models.TimeEntry
	var nestedItems []string

	for scanner.Scan() {
		line := scanner.Text()
		parsed := parseLine(line)

		// Track all page refs and hashtags
		journal.AllPageRefs = append(journal.AllPageRefs, parsed.PageRefs...)
		journal.AllHashtags = append(journal.AllHashtags, parsed.Hashtags...)

		// Count words
		journal.WordCount += len(strings.Fields(parsed.Content))

		// Check if this is a top-level bullet (new entry)
		trimmed := strings.TrimSpace(parsed.Raw)
		isTopLevel := parsed.IndentLevel == 0 && strings.HasPrefix(trimmed, "-") && len(trimmed) > 1

		if isTopLevel {
			// Save previous entry if exists
			if currentEntry != nil {
				currentEntry.NestedItems = nestedItems
				journal.TimeEntries = append(journal.TimeEntries, *currentEntry)
				journal.EntryCount++
			}

			// Start new entry - use timestamp if available, otherwise leave empty
			timeLabel := parsed.Time

			currentEntry = &models.TimeEntry{
				Time:     timeLabel,
				Content:  parsed.Content,
				PageRefs: parsed.PageRefs,
				Hashtags: parsed.Hashtags,
				Status:   parsed.Status,
			}
			nestedItems = []string{}
		} else if currentEntry != nil && parsed.IndentLevel > 0 {
			// This is a nested item under the current entry
			nestedItems = append(nestedItems, strings.TrimSpace(parsed.Raw))
		}
	}

	// Save last entry
	if currentEntry != nil {
		currentEntry.NestedItems = nestedItems
		journal.TimeEntries = append(journal.TimeEntries, *currentEntry)
		journal.EntryCount++
	}

	// Deduplicate page refs and hashtags
	journal.AllPageRefs = unique(journal.AllPageRefs)
	journal.AllHashtags = unique(journal.AllHashtags)

	return journal, scanner.Err()
}

// parseLine parses a single line and extracts metadata
func parseLine(line string) models.ParsedLine {
	parsed := models.ParsedLine{
		Raw:         line,
		IndentLevel: countIndent(line),
		PageRefs:    []string{},
		Hashtags:    []string{},
	}

	trimmed := strings.TrimSpace(line)

	// Check for time entry
	if matches := timePattern.FindStringSubmatch(trimmed); len(matches) > 1 {
		parsed.IsTimeEntry = true
		parsed.Time = matches[1]
		// Remove time from content
		parsed.Content = strings.TrimSpace(timePattern.ReplaceAllString(trimmed, ""))
	} else {
		parsed.Content = trimmed
	}

	// Extract page references from [[Name]] format
	if matches := pageRefPattern.FindAllStringSubmatch(parsed.Content, -1); len(matches) > 0 {
		for _, match := range matches {
			parsed.PageRefs = append(parsed.PageRefs, match[1])
		}
	}

	// Extract page references from [@Name](url) format
	if matches := markdownLinkPattern.FindAllStringSubmatch(parsed.Content, -1); len(matches) > 0 {
		for _, match := range matches {
			parsed.PageRefs = append(parsed.PageRefs, match[1])
		}
	}

	// Extract hashtags
	if matches := hashtagPattern.FindAllStringSubmatch(parsed.Content, -1); len(matches) > 0 {
		for _, match := range matches {
			parsed.Hashtags = append(parsed.Hashtags, match[1])
		}
	}

	// Extract status
	if matches := statusPattern.FindStringSubmatch(parsed.Content); len(matches) > 1 {
		parsed.Status = matches[1]
	}

	return parsed
}

// countIndent counts the number of leading tabs/spaces
func countIndent(line string) int {
	count := 0
	for _, char := range line {
		if char == '\t' {
			count += 2 // Count tab as 2 spaces
		} else if char == ' ' {
			count++
		} else {
			break
		}
	}
	return count
}

// unique removes duplicates from a string slice
func unique(items []string) []string {
	seen := make(map[string]bool)
	result := []string{}
	for _, item := range items {
		if !seen[item] {
			seen[item] = true
			result = append(result, item)
		}
	}
	return result
}

// GetJournalByDate retrieves a specific journal by date
func (p *LogseqParser) GetJournalByDate(date string) (models.JournalEntry, error) {
	// Try with hyphens first (2025-06-15.md)
	filePath := filepath.Join(p.journalsPath, date+".md")
	if _, err := os.Stat(filePath); err == nil {
		return p.ParseJournalFile(filePath)
	}

	// Try with underscores (2025_06_15.md)
	dateWithUnderscores := strings.ReplaceAll(date, "-", "_")
	filePath = filepath.Join(p.journalsPath, dateWithUnderscores+".md")
	return p.ParseJournalFile(filePath)
}

// FilterJournals applies filter options to a list of journals
func FilterJournals(journals []models.JournalEntry, opts models.FilterOptions) []models.JournalEntry {
	filtered := []models.JournalEntry{}

	for _, journal := range journals {
		// Date range filter
		if opts.StartDate != "" && journal.Date < opts.StartDate {
			continue
		}
		if opts.EndDate != "" && journal.Date > opts.EndDate {
			continue
		}

		// Page ref filter
		if len(opts.PageRefs) > 0 {
			if !hasAny(journal.AllPageRefs, opts.PageRefs) {
				continue
			}
		}

		// Hashtag filter
		if len(opts.Hashtags) > 0 {
			if !hasAny(journal.AllHashtags, opts.Hashtags) {
				continue
			}
		}

		// Search filter - comprehensive search across all fields
		if opts.Search != "" {
			found := false
			searchLower := strings.ToLower(opts.Search)

			// Remove # prefix if searching for hashtag
			searchTerm := searchLower
			if strings.HasPrefix(searchTerm, "#") {
				searchTerm = strings.TrimPrefix(searchTerm, "#")
			}

			// Search in entry content
			for _, entry := range journal.TimeEntries {
				if strings.Contains(strings.ToLower(entry.Content), searchTerm) {
					found = true
					break
				}
			}

			// Search in page references
			if !found {
				for _, ref := range journal.AllPageRefs {
					if strings.Contains(strings.ToLower(ref), searchTerm) {
						found = true
						break
					}
				}
			}

			// Search in hashtags
			if !found {
				for _, tag := range journal.AllHashtags {
					if strings.Contains(strings.ToLower(tag), searchTerm) {
						found = true
						break
					}
				}
			}

			if !found {
				continue
			}
		}

		filtered = append(filtered, journal)
	}

	return filtered
}

// hasAny checks if any item from needles exists in haystack
func hasAny(haystack, needles []string) bool {
	haystackMap := make(map[string]bool)
	for _, item := range haystack {
		haystackMap[item] = true
	}
	for _, needle := range needles {
		if haystackMap[needle] {
			return true
		}
	}
	return false
}
