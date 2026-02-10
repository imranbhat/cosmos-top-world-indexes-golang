# Global-20 Index Monitor (GIM)

A high-performance microservices architecture in Go that monitors the top 20 global stock indexes, identifies top 5 gainers/losers, and visualizes them in a professional Bloomberg-style dashboard.

## 🏗 Architecture

```
┌─────────────────────────────────────────────────────────────────────┐
│                         Frontend (React)                             │
│                    Port 3000 - Dark Mode UI                          │
└───────────────────────────────┬─────────────────────────────────────┘
                                │ WebSocket + REST
                                ▼
┌─────────────────────────────────────────────────────────────────────┐
│                    Gateway Service (BFF)                             │
│                 Port 9093 - Gin + WebSocket                         │
└───────────────────────────────┬─────────────────────────────────────┘
                                │
        ┌───────────────────────┼───────────────────────┐
        ▼                       ▼                       ▼
┌───────────────┐     ┌───────────────┐     ┌───────────────┐
│  Ingestion    │     │   Analytics   │     │    Redis      │
│   Engine      │     │   Service     │     │    Cache      │
│  Port 9091    │     │  Port 9092    │     │  Port 6379    │
└───────────────┘     └───────────────┘     └───────────────┘

┌─────────────────────────────────────────────────────────────────────┐
│                    Observability Stack                               │
│           Prometheus (9090) + Grafana (3001)                        │
└─────────────────────────────────────────────────────────────────────┘
```

## 🚀 Quick Start

### Prerequisites
- Docker & Docker Compose
- Go 1.22+ (for local development)
- Node.js 20+ (for frontend development)

### Run with Docker Compose

```bash
# Start all services
docker-compose up -d

# View logs
docker-compose logs -f

# Stop all services
docker-compose down
```

### Access Points
- **Frontend Dashboard**: http://localhost:3000
- **Gateway API**: http://localhost:9093
- **Prometheus**: http://localhost:9090
- **Grafana**: http://localhost:3001 (admin/admin)

## 📊 Monitored Indexes

| Symbol | Index | Country |
|--------|-------|---------|
| SPX | S&P 500 | 🇺🇸 USA |
| DJI | Dow Jones | 🇺🇸 USA |
| IXIC | NASDAQ | 🇺🇸 USA |
| FTSE | FTSE 100 | 🇬🇧 UK |
| DAX | DAX 40 | 🇩🇪 Germany |
| N225 | Nikkei 225 | 🇯🇵 Japan |
| TASI | Tadawul | 🇸🇦 Saudi Arabia |
| ... | +13 more | Global |

## 🔧 Development

### Backend (Go)
```bash
cd backend
go mod download
go run ./cmd/ingestion   # Start Ingestion Engine
go run ./cmd/analytics   # Start Analytics Service
go run ./cmd/gateway     # Start Gateway Service
```

### Frontend (React)
```bash
cd frontend
npm install
npm run dev
```

## 📡 API Endpoints

| Endpoint | Method | Description |
|----------|--------|-------------|
| `/api/indexes` | GET | All 20 indexes |
| `/api/indexes/:symbol` | GET | Single index |
| `/api/movers` | GET | Top 5 leaders/laggards |
| `/api/pnl` | GET | Daily P&L summary |
| `/ws` | WS | Real-time updates (5s) |

## 📈 Prometheus Metrics

- `gim_ingestion_index_fetch_duration_seconds` - API latency
- `gim_ingestion_api_errors_total` - Error count
- `gim_gateway_websocket_connections` - Active WS clients
- `gim_analytics_data_freshness_seconds` - Data age

## 📁 Project Structure

```
├── backend/
│   ├── cmd/
│   │   ├── ingestion/    # Ingestion Engine
│   │   ├── analytics/    # Analytics Service
│   │   └── gateway/      # Gateway BFF
│   ├── internal/
│   │   ├── domain/       # Domain models
│   │   ├── worker/       # Worker pool
│   │   ├── repository/   # Redis repository
│   │   ├── service/      # Business logic
│   │   ├── handler/      # HTTP handlers
│   │   └── middleware/   # Prometheus middleware
│   └── pkg/
│       ├── redis/        # Redis client
│       ├── logger/       # Structured logger
│       └── metrics/      # Prometheus metrics
├── frontend/
│   └── src/
│       ├── components/   # React components
│       ├── hooks/        # Custom hooks
│       └── styles/       # CSS styles
├── observability/
│   ├── prometheus.yml
│   └── grafana/
└── docker-compose.yml
```

## 🎨 Features

- ✅ Real-time WebSocket updates (5s interval)
- ✅ Worker Pool pattern for concurrent API calls
- ✅ Prometheus metrics & Grafana dashboard
- ✅ Bloomberg-inspired dark mode UI
- ✅ Top 5 Leaders/Laggards with charts
- ✅ Redis caching for performance
- ✅ Clean Architecture with DI
- ✅ Context timeouts for API safety
- ✅ Graceful shutdown

## 📝 License

MIT
