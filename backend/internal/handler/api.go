package handler

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/imranbhat/gim/internal/repository"
	"github.com/imranbhat/gim/internal/service"
	"github.com/imranbhat/gim/pkg/logger"
)

// APIHandler handles REST API endpoints
type APIHandler struct {
	repo      *repository.IndexRepository
	analytics *service.AnalyticsService
	logger    *logger.Logger
}

// NewAPIHandler creates a new APIHandler
func NewAPIHandler(repo *repository.IndexRepository, analytics *service.AnalyticsService, logger *logger.Logger) *APIHandler {
	return &APIHandler{
		repo:      repo,
		analytics: analytics,
		logger:    logger,
	}
}

// HealthCheck returns the service health status
func (h *APIHandler) HealthCheck(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"status":    "healthy",
		"timestamp": time.Now().Format(time.RFC3339),
	})
}

// GetAllIndexes returns all monitored indexes
func (h *APIHandler) GetAllIndexes(c *gin.Context) {
	indexes, err := h.repo.GetAllIndexes(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to fetch indexes"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"data":      indexes,
		"count":     len(indexes),
		"timestamp": time.Now().Format(time.RFC3339),
	})
}

// GetTopMovers returns the top 5 gainers and losers
func (h *APIHandler) GetTopMovers(c *gin.Context) {
	movers, err := h.repo.GetTopMovers(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to fetch top movers"})
		return
	}

	c.JSON(http.StatusOK, movers)
}

// GetIndex returns a specific index by symbol
func (h *APIHandler) GetIndex(c *gin.Context) {
	symbol := c.Param("symbol")
	if symbol == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "symbol is required"})
		return
	}

	index, err := h.repo.GetIndex(c.Request.Context(), symbol)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "index not found"})
		return
	}

	c.JSON(http.StatusOK, index)
}

// GetPnL returns the daily P&L summary
func (h *APIHandler) GetPnL(c *gin.Context) {
	indexes, err := h.repo.GetAllIndexes(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to calculate P&L"})
		return
	}

	pnl := h.analytics.CalculateDailyPnL(indexes)
	c.JSON(http.StatusOK, pnl)
}

// GetDataFreshness returns the age of the most recent data
func (h *APIHandler) GetDataFreshness(c *gin.Context) {
	lastUpdate, err := h.repo.GetLastUpdateTime(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to get data freshness"})
		return
	}

	age := time.Since(lastUpdate)
	c.JSON(http.StatusOK, gin.H{
		"last_update":    lastUpdate.Format(time.RFC3339),
		"age_seconds":    age.Seconds(),
		"is_stale":       age > 5*time.Minute,
	})
}
