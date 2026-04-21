package services

import (
	"logsec-backend/models"
	"sort"
)

// Aggregator handles statistical aggregation of journal data
type Aggregator struct{}

// NewAggregator creates a new aggregator instance
func NewAggregator() *Aggregator {
	return &Aggregator{}
}

// GenerateStats creates comprehensive statistics from journal entries
func (a *Aggregator) GenerateStats(journals []models.JournalEntry) models.StatsResponse {
	stats := models.StatsResponse{
		ActivityByDate: []models.ActivityStats{},
		EntriesByDate:  make(map[string]int),
	}

	pageRefCounts := make(map[string]int)
	hashtagCounts := make(map[string]int)
	var minDate, maxDate string

	for i, journal := range journals {
		// Track date range
		if i == 0 {
			minDate = journal.Date
			maxDate = journal.Date
		} else {
			if journal.Date < minDate {
				minDate = journal.Date
			}
			if journal.Date > maxDate {
				maxDate = journal.Date
			}
		}

		// Aggregate totals
		stats.TotalEntries += journal.EntryCount
		stats.TotalWords += journal.WordCount

		// Activity by date
		stats.ActivityByDate = append(stats.ActivityByDate, models.ActivityStats{
			Date:       journal.Date,
			EntryCount: journal.EntryCount,
			WordCount:  journal.WordCount,
		})
		stats.EntriesByDate[journal.Date] = journal.EntryCount

		// Count page refs
		for _, ref := range journal.AllPageRefs {
			pageRefCounts[ref]++
		}

		// Count hashtags
		for _, tag := range journal.AllHashtags {
			hashtagCounts[tag]++
		}
	}

	// Set date range
	stats.DateRange = models.DateRange{
		Start: minDate,
		End:   maxDate,
	}

	// Get top page refs (top 10)
	stats.TopPageRefs = getTopN(pageRefCounts, 10)

	// Get top hashtags (top 10)
	stats.TopHashtags = getTopN(hashtagCounts, 10)

	// Sort activity by date
	sort.Slice(stats.ActivityByDate, func(i, j int) bool {
		return stats.ActivityByDate[i].Date < stats.ActivityByDate[j].Date
	})

	return stats
}

// getTopN returns the top N items by count
func getTopN(counts map[string]int, n int) []models.FrequencyItem {
	items := make([]models.FrequencyItem, 0, len(counts))
	for name, count := range counts {
		items = append(items, models.FrequencyItem{
			Name:  name,
			Count: count,
		})
	}

	// Sort by count descending
	sort.Slice(items, func(i, j int) bool {
		return items[i].Count > items[j].Count
	})

	// Return top N
	if len(items) > n {
		items = items[:n]
	}

	return items
}

// GetActivityHeatmapData returns data formatted for calendar heatmap
func (a *Aggregator) GetActivityHeatmapData(journals []models.JournalEntry) []models.ActivityStats {
	activityMap := make(map[string]models.ActivityStats)

	for _, journal := range journals {
		activityMap[journal.Date] = models.ActivityStats{
			Date:       journal.Date,
			EntryCount: journal.EntryCount,
			WordCount:  journal.WordCount,
		}
	}

	// Convert to slice
	activity := make([]models.ActivityStats, 0, len(activityMap))
	for _, stats := range activityMap {
		activity = append(activity, stats)
	}

	// Sort by date
	sort.Slice(activity, func(i, j int) bool {
		return activity[i].Date < activity[j].Date
	})

	return activity
}
