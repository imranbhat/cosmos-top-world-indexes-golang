package middleware

import (
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/imranbhat/gim/pkg/metrics"
)

// Prometheus returns a Gin middleware that instruments HTTP requests
func Prometheus(m *metrics.Metrics) gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		path := c.FullPath()
		if path == "" {
			path = c.Request.URL.Path
		}

		// Process request
		c.Next()

		// Record metrics
		duration := time.Since(start).Seconds()
		status := strconv.Itoa(c.Writer.Status())
		method := c.Request.Method

		m.HTTPRequestDuration.WithLabelValues(method, path, status).Observe(duration)
		m.HTTPRequestsTotal.WithLabelValues(method, path, status).Inc()
	}
}
