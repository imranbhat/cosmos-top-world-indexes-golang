Project Name: Global-20 Index Monitor (GIM) Stack: Go (Backend), Redis (Cache), Prometheus/Grafana (Observability), React/Tailwind (UI).

Objective: > I need to build a high-performance microservices architecture in Go that monitors the top 20 global stock indexes (e.g., S&P 500, TASI, FTSE 100). The system must identify the top 5 gainers/losers within those indexes and visualize them in a professional, high-fidelity dashboard.

Architecture Requirements (Deliver in Go):

Service 1: Ingestion Engine: > * Implement a Worker Pool pattern to handle concurrent API calls to [Specify API, e.g., Twelve Data].

Integrate prometheus/client_golang to track index_fetch_duration_seconds and api_errors_total.

Use context.WithTimeout for each API request to prevent hanging goroutines.

Service 2: Analytics & Storage: > * Create a logic layer that calculates daily P&L.

Implement a Redis Repository to cache the "Top 5 Leaders/Laggards" as a JSON blob or Hash set to reduce DB load.

Service 3: Real-time Gateway (BFF):

Build a Gin-gonic server that exposes a WebSocket endpoint.

Broadcast price updates to connected clients every 5 seconds.

Observability Requirements:

Provide a docker-compose.yml that bootstraps Prometheus and Grafana.

Provide a prometheus.yml config that scrapes the Go services.

Design a Grafana Dashboard JSON outline that includes panels for:

API Latency per Index (Heatmap).

Goroutine Count (Gauge).

Data Freshness (Stat panel).

Frontend Requirements (Beautiful UI):

Use React with Vite and Tailwind CSS.

Utilize Tremor.so components for the Comparison Charts.

Create a "Dark Mode" financial aesthetic similar to Bloomberg or TradingView.

Technical Deliverables:

Complete project folder structure (Clean Architecture).

The internal/worker logic in Go using channels.

The Prometheus instrumentation middleware for the Gin API.

A docker-compose setup for the entire stack.

Constraint: Avoid using global variables; use Dependency Injection for the Redis client and Logger. Use Go 1.22+ features (like enhanced routing).