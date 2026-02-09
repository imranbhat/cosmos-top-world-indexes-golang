package handler

import (
	"context"
	"encoding/json"
	"net/http"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"
	"github.com/imranbhat/gim/internal/domain"
	"github.com/imranbhat/gim/internal/repository"
	"github.com/imranbhat/gim/pkg/logger"
	"github.com/imranbhat/gim/pkg/metrics"
)

var upgrader = websocket.Upgrader{
	ReadBufferSize:  1024,
	WriteBufferSize: 1024,
	CheckOrigin: func(r *http.Request) bool {
		return true // Allow all origins for development
	},
}

// WebSocketHandler manages WebSocket connections
type WebSocketHandler struct {
	repo      *repository.IndexRepository
	logger    *logger.Logger
	metrics   *metrics.Metrics
	clients   map[*websocket.Conn]bool
	clientsMu sync.RWMutex
	broadcast chan domain.PriceUpdate
	done      chan struct{}
}

// NewWebSocketHandler creates a new WebSocketHandler
func NewWebSocketHandler(repo *repository.IndexRepository, logger *logger.Logger, metrics *metrics.Metrics) *WebSocketHandler {
	return &WebSocketHandler{
		repo:      repo,
		logger:    logger,
		metrics:   metrics,
		clients:   make(map[*websocket.Conn]bool),
		broadcast: make(chan domain.PriceUpdate, 10),
		done:      make(chan struct{}),
	}
}

// HandleWebSocket handles WebSocket upgrade and connection
func (h *WebSocketHandler) HandleWebSocket(c *gin.Context) {
	conn, err := upgrader.Upgrade(c.Writer, c.Request, nil)
	if err != nil {
		h.logger.Error("failed to upgrade websocket", logger.Error(err))
		return
	}

	h.clientsMu.Lock()
	h.clients[conn] = true
	h.metrics.WebSocketConnections.Inc()
	h.clientsMu.Unlock()

	h.logger.Info("new websocket connection",
		logger.Int("total_clients", len(h.clients)),
	)

	// Send initial data
	h.sendInitialData(conn)

	// Handle connection close
	go h.handleConnection(conn)
}

// handleConnection reads from the connection and handles disconnection
func (h *WebSocketHandler) handleConnection(conn *websocket.Conn) {
	defer func() {
		h.clientsMu.Lock()
		delete(h.clients, conn)
		h.metrics.WebSocketConnections.Dec()
		h.clientsMu.Unlock()
		conn.Close()
		h.logger.Info("websocket connection closed",
			logger.Int("remaining_clients", len(h.clients)),
		)
	}()

	for {
		_, _, err := conn.ReadMessage()
		if err != nil {
			if websocket.IsUnexpectedCloseError(err, websocket.CloseGoingAway, websocket.CloseAbnormalClosure) {
				h.logger.Error("websocket error", logger.Error(err))
			}
			break
		}
	}
}

// sendInitialData sends current data to a newly connected client
func (h *WebSocketHandler) sendInitialData(conn *websocket.Conn) {
	ctx := context.Background()

	indexes, err := h.repo.GetAllIndexes(ctx)
	if err != nil {
		h.logger.Error("failed to get indexes for initial data", logger.Error(err))
		return
	}

	movers, err := h.repo.GetTopMovers(ctx)
	if err != nil {
		h.logger.Error("failed to get top movers for initial data", logger.Error(err))
		movers = &domain.TopMovers{}
	}

	update := domain.PriceUpdate{
		Type:      "initial",
		Indexes:   indexes,
		TopMovers: *movers,
		Timestamp: time.Now(),
	}

	data, _ := json.Marshal(update)
	conn.WriteMessage(websocket.TextMessage, data)
}

// StartBroadcaster starts the broadcast loop that sends updates every 5 seconds
func (h *WebSocketHandler) StartBroadcaster() {
	ticker := time.NewTicker(5 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-h.done:
			return
		case <-ticker.C:
			h.broadcastUpdate()
		case update := <-h.broadcast:
			h.sendToAll(update)
		}
	}
}

// broadcastUpdate fetches latest data and broadcasts to all clients
func (h *WebSocketHandler) broadcastUpdate() {
	ctx := context.Background()
	indexes, err := h.repo.GetAllIndexes(ctx)
	if err != nil {
		h.logger.Error("failed to get indexes for broadcast", logger.Error(err))
		return
	}

	movers, err := h.repo.GetTopMovers(ctx)
	if err != nil {
		h.logger.Error("failed to get top movers for broadcast", logger.Error(err))
		movers = &domain.TopMovers{}
	}

	update := domain.PriceUpdate{
		Type:      "update",
		Indexes:   indexes,
		TopMovers: *movers,
		Timestamp: time.Now(),
	}

	h.sendToAll(update)
}

// sendToAll sends an update to all connected clients
func (h *WebSocketHandler) sendToAll(update domain.PriceUpdate) {
	data, err := json.Marshal(update)
	if err != nil {
		h.logger.Error("failed to marshal update", logger.Error(err))
		return
	}

	h.clientsMu.RLock()
	defer h.clientsMu.RUnlock()

	for conn := range h.clients {
		err := conn.WriteMessage(websocket.TextMessage, data)
		if err != nil {
			h.logger.Error("failed to send to client", logger.Error(err))
			continue
		}
		h.metrics.WebSocketMessages.Inc()
	}
}

// Stop gracefully stops the broadcaster
func (h *WebSocketHandler) Stop() {
	close(h.done)
}
