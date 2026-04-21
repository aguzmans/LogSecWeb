package handlers

import (
	"logsec-backend/models"
	"logsec-backend/parser"
	"logsec-backend/services"
	"net/http"

	"github.com/gin-gonic/gin"
)

// JournalsHandler handles journal-related HTTP requests
type JournalsHandler struct {
	parser     *parser.LogseqParser
	aggregator *services.Aggregator
}

// NewJournalsHandler creates a new handler instance
func NewJournalsHandler(journalsPath string) *JournalsHandler {
	return &JournalsHandler{
		parser:     parser.NewLogseqParser(journalsPath),
		aggregator: services.NewAggregator(),
	}
}

// GetAllJournals returns all journal entries with optional filtering
func (h *JournalsHandler) GetAllJournals(c *gin.Context) {
	var filters models.FilterOptions
	if err := c.ShouldBindQuery(&filters); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	journals, err := h.parser.ParseAllJournals()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to parse journals"})
		return
	}

	// Apply filters
	filtered := parser.FilterJournals(journals, filters)

	c.JSON(http.StatusOK, gin.H{
		"journals": filtered,
		"total":    len(filtered),
	})
}

// GetJournalByDate returns a specific journal by date
func (h *JournalsHandler) GetJournalByDate(c *gin.Context) {
	date := c.Param("date")

	journal, err := h.parser.GetJournalByDate(date)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Journal not found"})
		return
	}

	c.JSON(http.StatusOK, journal)
}

// GetStats returns aggregated statistics
func (h *JournalsHandler) GetStats(c *gin.Context) {
	journals, err := h.parser.ParseAllJournals()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to parse journals"})
		return
	}

	stats := h.aggregator.GenerateStats(journals)
	c.JSON(http.StatusOK, stats)
}

// GetActivityHeatmap returns heatmap data
func (h *JournalsHandler) GetActivityHeatmap(c *gin.Context) {
	journals, err := h.parser.ParseAllJournals()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to parse journals"})
		return
	}

	heatmapData := h.aggregator.GetActivityHeatmapData(journals)
	c.JSON(http.StatusOK, gin.H{
		"activity": heatmapData,
	})
}

// HealthCheck returns server health status
func (h *JournalsHandler) HealthCheck(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"status":  "healthy",
		"service": "logsec-backend",
	})
}
