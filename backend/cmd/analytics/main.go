package main

import (
	"context"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	"github.com/imranbhat/gim/internal/repository"
	"github.com/imranbhat/gim/internal/service"
	"github.com/imranbhat/gim/pkg/logger"
	"github.com/imranbhat/gim/pkg/metrics"
	"github.com/imranbhat/gim/pkg/redis"
)

func main() {
	// Initialize logger
	log := logger.New("analytics-service")
	defer log.Sync()

	// Initialize metrics
	m := metrics.New("gim_analytics")

	// Initialize Redis connection
	redisClient, err := redis.New(redis.Config{
		Host:     getEnv("REDIS_HOST", "localhost"),
		Port:     getEnv("REDIS_PORT", "6379"),
		Password: getEnv("REDIS_PASSWORD", ""),
		DB:       0,
	})
	if err != nil {
		log.Fatal("failed to connect to redis", logger.Error(err))
	}
	defer redisClient.Close()
	log.Info("connected to redis")

	// Initialize services
	repo := repository.NewIndexRepository(redisClient, log)
	analytics := service.NewAnalyticsService()

	// Start background P&L calculation
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	go runAnalyticsLoop(ctx, repo, analytics, m, log)

	// Start HTTP server
	router := gin.New()
	router.Use(gin.Recovery())

	// Health endpoint
	router.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "healthy"})
	})

	// Metrics endpoint
	router.GET("/metrics", gin.WrapH(promhttp.Handler()))

	// Analytics endpoints
	router.GET("/api/pnl", func(c *gin.Context) {
		indexes, err := repo.GetAllIndexes(c.Request.Context())
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		pnl := analytics.CalculateDailyPnL(indexes)
		c.JSON(http.StatusOK, pnl)
	})

	router.GET("/api/movers", func(c *gin.Context) {
		movers, err := repo.GetTopMovers(c.Request.Context())
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
			return
		}
		c.JSON(http.StatusOK, movers)
	})

	server := &http.Server{
		Addr:    ":9092",
		Handler: router,
	}

	go func() {
		log.Info("analytics service starting on :9092")
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatal("failed to start server", logger.Error(err))
		}
	}()

	// Graceful shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Info("shutting down analytics service...")
	cancel()

	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer shutdownCancel()
	server.Shutdown(shutdownCtx)

	log.Info("analytics service stopped")
}

// runAnalyticsLoop periodically recalculates analytics
func runAnalyticsLoop(ctx context.Context, repo *repository.IndexRepository, analytics *service.AnalyticsService, m *metrics.Metrics, log *logger.Logger) {
	ticker := time.NewTicker(10 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			indexes, err := repo.GetAllIndexes(context.Background())
			if err != nil {
				continue
			}

			// Update data freshness metric
			lastUpdate, err := repo.GetLastUpdateTime(context.Background())
			if err == nil {
				m.DataFreshnessAge.Set(time.Since(lastUpdate).Seconds())
			}

			// Recalculate top movers
			movers := analytics.CalculateTopMovers(indexes)
			if err := repo.SaveTopMovers(context.Background(), movers); err != nil {
				log.Error("failed to update top movers", logger.Error(err))
			}
		}
	}
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}
