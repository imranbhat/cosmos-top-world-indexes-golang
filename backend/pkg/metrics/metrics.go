package metrics

import (
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
)

// Metrics holds all Prometheus metrics for the application
type Metrics struct {
	// Ingestion metrics
	IndexFetchDuration *prometheus.HistogramVec
	APIErrorsTotal     *prometheus.CounterVec
	IndexesUpdated     prometheus.Counter

	// HTTP metrics
	HTTPRequestDuration *prometheus.HistogramVec
	HTTPRequestsTotal   *prometheus.CounterVec

	// WebSocket metrics
	WebSocketConnections prometheus.Gauge
	WebSocketMessages    prometheus.Counter

	// Business metrics
	TopMoversUpdated  prometheus.Counter
	DataFreshnessAge  prometheus.Gauge
	ActiveGoroutines  prometheus.Gauge
}

// New creates a new Metrics instance with all metrics registered
func New(namespace string) *Metrics {
	return &Metrics{
		IndexFetchDuration: promauto.NewHistogramVec(
			prometheus.HistogramOpts{
				Namespace: namespace,
				Name:      "index_fetch_duration_seconds",
				Help:      "Duration of index data fetch operations",
				Buckets:   []float64{0.1, 0.25, 0.5, 1, 2.5, 5, 10},
			},
			[]string{"index", "status"},
		),
		APIErrorsTotal: promauto.NewCounterVec(
			prometheus.CounterOpts{
				Namespace: namespace,
				Name:      "api_errors_total",
				Help:      "Total number of API errors",
			},
			[]string{"index", "error_type"},
		),
		IndexesUpdated: promauto.NewCounter(
			prometheus.CounterOpts{
				Namespace: namespace,
				Name:      "indexes_updated_total",
				Help:      "Total number of index updates",
			},
		),
		HTTPRequestDuration: promauto.NewHistogramVec(
			prometheus.HistogramOpts{
				Namespace: namespace,
				Name:      "http_request_duration_seconds",
				Help:      "Duration of HTTP requests",
				Buckets:   prometheus.DefBuckets,
			},
			[]string{"method", "path", "status"},
		),
		HTTPRequestsTotal: promauto.NewCounterVec(
			prometheus.CounterOpts{
				Namespace: namespace,
				Name:      "http_requests_total",
				Help:      "Total number of HTTP requests",
			},
			[]string{"method", "path", "status"},
		),
		WebSocketConnections: promauto.NewGauge(
			prometheus.GaugeOpts{
				Namespace: namespace,
				Name:      "websocket_connections",
				Help:      "Current number of WebSocket connections",
			},
		),
		WebSocketMessages: promauto.NewCounter(
			prometheus.CounterOpts{
				Namespace: namespace,
				Name:      "websocket_messages_total",
				Help:      "Total WebSocket messages sent",
			},
		),
		TopMoversUpdated: promauto.NewCounter(
			prometheus.CounterOpts{
				Namespace: namespace,
				Name:      "top_movers_updated_total",
				Help:      "Total number of top movers updates",
			},
		),
		DataFreshnessAge: promauto.NewGauge(
			prometheus.GaugeOpts{
				Namespace: namespace,
				Name:      "data_freshness_seconds",
				Help:      "Age of the most recent data in seconds",
			},
		),
		ActiveGoroutines: promauto.NewGauge(
			prometheus.GaugeOpts{
				Namespace: namespace,
				Name:      "active_goroutines",
				Help:      "Number of active goroutines",
			},
		),
	}
}
