package main

import (
	"context"
	"net/http"
	"os"
	"os/signal"
	"runtime"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	"github.com/imranbhat/gim/internal/domain"
	"github.com/imranbhat/gim/internal/repository"
	"github.com/imranbhat/gim/internal/service"
	"github.com/imranbhat/gim/internal/worker"
	"github.com/imranbhat/gim/pkg/logger"
	"github.com/imranbhat/gim/pkg/metrics"
	"github.com/imranbhat/gim/pkg/redis"
)

func main() {
	// Initialize logger
	log := logger.New("ingestion-engine")
	defer log.Sync()

	// Initialize metrics
	m := metrics.New("gim_ingestion")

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
	fetcher := service.NewIndexFetcher(log, true) // Use mock data
	analytics := service.NewAnalyticsService()

	// Initialize worker pool
	pool := worker.NewPool(5, fetcher, log, m)

	// Create cancelable context
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// Start worker pool
	pool.Start(ctx)

	// Start result collector
	go collectResults(ctx, pool, repo, analytics, m, log)

	// Start ingestion loop
	go runIngestionLoop(ctx, pool, m)

	// Start metrics server
	router := gin.New()
	router.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "healthy"})
	})
	router.GET("/metrics", gin.WrapH(promhttp.Handler()))

	server := &http.Server{
		Addr:    ":9091",
		Handler: router,
	}

	go func() {
		log.Info("ingestion engine metrics server starting on :9091")
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatal("failed to start server", logger.Error(err))
		}
	}()

	// Graceful shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Info("shutting down ingestion engine...")
	cancel()
	pool.Stop()

	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer shutdownCancel()
	server.Shutdown(shutdownCtx)

	log.Info("ingestion engine stopped")
}

// runIngestionLoop fetches all indexes every 30 seconds
func runIngestionLoop(ctx context.Context, pool *worker.Pool, m *metrics.Metrics) {
	ticker := time.NewTicker(30 * time.Second)
	defer ticker.Stop()

	// Fetch immediately on start
	submitJobs(pool)

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			// Update goroutine count metric
			m.ActiveGoroutines.Set(float64(runtime.NumGoroutine()))
			submitJobs(pool)
		}
	}
}

// submitJobs submits fetch jobs for all global indexes
func submitJobs(pool *worker.Pool) {
	for _, idx := range domain.GlobalIndexes {
		pool.Submit(domain.FetchJob{
			Symbol:  idx.Symbol,
			Timeout: 30 * time.Second,
		})
	}
}

// collectResults collects results from workers and saves to Redis
func collectResults(ctx context.Context, pool *worker.Pool, repo *repository.IndexRepository, analytics *service.AnalyticsService, m *metrics.Metrics, log *logger.Logger) {
	var indexes []domain.Index
	batchSize := len(domain.GlobalIndexes)
	collected := 0

	for {
		select {
		case <-ctx.Done():
			return
		case result, ok := <-pool.Results():
			if !ok {
				return
			}
			if result.Error != nil {
				continue
			}
			if result.Index != nil {
				indexes = append(indexes, *result.Index)
				collected++

				// Save individual index
				repo.SaveIndex(context.Background(), result.Index)
			}

			// When batch is complete, calculate top movers
			if collected >= batchSize {
				// Save all indexes
				if err := repo.SaveAllIndexes(context.Background(), indexes); err != nil {
					log.Error("failed to save indexes", logger.Error(err))
				}

				// Calculate and save top movers
				movers := analytics.CalculateTopMovers(indexes)
				if err := repo.SaveTopMovers(context.Background(), movers); err != nil {
					log.Error("failed to save top movers", logger.Error(err))
				}

				m.TopMoversUpdated.Inc()
				m.DataFreshnessAge.Set(0) // Data is fresh

				log.Info("batch complete",
					logger.Int("indexes_updated", len(indexes)),
				)

				// Reset for next batch
				indexes = nil
				collected = 0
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
