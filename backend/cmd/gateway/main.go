package main

import (
	"context"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	"github.com/imranbhat/gim/internal/handler"
	"github.com/imranbhat/gim/internal/middleware"
	"github.com/imranbhat/gim/internal/repository"
	"github.com/imranbhat/gim/internal/service"
	"github.com/imranbhat/gim/pkg/logger"
	"github.com/imranbhat/gim/pkg/metrics"
	"github.com/imranbhat/gim/pkg/redis"
)

func main() {
	// Initialize logger
	log := logger.New("gateway-service")
	defer log.Sync()

	// Initialize metrics
	m := metrics.New("gim_gateway")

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

	// Initialize services and handlers
	repo := repository.NewIndexRepository(redisClient, log)
	analytics := service.NewAnalyticsService()
	apiHandler := handler.NewAPIHandler(repo, analytics, log)
	wsHandler := handler.NewWebSocketHandler(repo, log, m)

	// Start WebSocket broadcaster
	go wsHandler.StartBroadcaster()

	// Setup Gin router
	router := gin.New()
	router.Use(gin.Recovery())
	router.Use(middleware.Prometheus(m))

	// CORS configuration for frontend
	router.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"http://localhost:3000", "http://localhost:5173"},
		AllowMethods:     []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Accept", "Authorization"},
		AllowCredentials: true,
		MaxAge:           12 * time.Hour,
	}))

	// Health and metrics endpoints
	router.GET("/health", apiHandler.HealthCheck)
	router.GET("/metrics", gin.WrapH(promhttp.Handler()))

	// API routes (using Go 1.22+ enhanced routing)
	api := router.Group("/api")
	{
		api.GET("/indexes", apiHandler.GetAllIndexes)
		api.GET("/indexes/:symbol", apiHandler.GetIndex)
		api.GET("/movers", apiHandler.GetTopMovers)
		api.GET("/pnl", apiHandler.GetPnL)
		api.GET("/freshness", apiHandler.GetDataFreshness)
	}

	// WebSocket endpoint
	router.GET("/ws", wsHandler.HandleWebSocket)

	server := &http.Server{
		Addr:    ":9093",
		Handler: router,
	}

	go func() {
		log.Info("gateway service starting on :9093")
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatal("failed to start server", logger.Error(err))
		}
	}()

	// Graceful shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Info("shutting down gateway service...")
	wsHandler.Stop()

	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer shutdownCancel()
	server.Shutdown(shutdownCtx)

	log.Info("gateway service stopped")
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}
