package handlers

import (
	"log"
	"net/http"
	"sync"
	"time"
	"virallens/internal/models"
	"virallens/internal/repository"

	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"
)

var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool {
		return true // Allow all origins for development
	},
}

// Connection manager to track active WebSocket connections per tenant with event batching
type ConnectionManager struct {
	connections map[string][]*websocket.Conn // tenantID -> list of connections
	eventBuffer map[string][]*models.Event   // tenantID -> buffered events
	flushTicker map[string]*time.Ticker      // tenantID -> ticker for flushing
	mu          sync.RWMutex
	bufferMu    sync.Mutex
}

const (
	batchSize     = 100
	flushInterval = 3 * time.Second
)

var connManager = &ConnectionManager{
	connections: make(map[string][]*websocket.Conn),
	eventBuffer: make(map[string][]*models.Event),
	flushTicker: make(map[string]*time.Ticker),
}

func (cm *ConnectionManager) AddConnection(tenantID string, conn *websocket.Conn) {
	cm.mu.Lock()
	defer cm.mu.Unlock()
	cm.connections[tenantID] = append(cm.connections[tenantID], conn)

	// Initialize buffer and ticker if not exists
	cm.bufferMu.Lock()
	defer cm.bufferMu.Unlock()

	if _, exists := cm.eventBuffer[tenantID]; !exists {
		cm.eventBuffer[tenantID] = make([]*models.Event, 0, batchSize)
		ticker := time.NewTicker(flushInterval)
		cm.flushTicker[tenantID] = ticker

		// Start flush goroutine for this tenant
		go cm.flushPeriodically(tenantID)
	}

	log.Printf("[ConnManager] Added connection for tenant %s. Total: %d", tenantID, len(cm.connections[tenantID]))
}

func (cm *ConnectionManager) flushPeriodically(tenantID string) {
	ticker := cm.flushTicker[tenantID]
	for range ticker.C {
		cm.flushBuffer(tenantID)
	}
}

func (cm *ConnectionManager) flushBuffer(tenantID string) {
	cm.bufferMu.Lock()
	buffer := cm.eventBuffer[tenantID]
	if len(buffer) == 0 {
		cm.bufferMu.Unlock()
		return
	}
	// Create a copy of the buffer and reset it
	bufferCopy := make([]*models.Event, len(buffer))
	copy(bufferCopy, buffer)
	cm.eventBuffer[tenantID] = make([]*models.Event, 0, batchSize)
	cm.bufferMu.Unlock()

	cm.mu.RLock()
	conns := cm.connections[tenantID]
	cm.mu.RUnlock()

	if len(conns) == 0 {
		return
	}

	response := WSResponse{
		Type:   "events",
		Events: bufferCopy,
	}

	for _, conn := range conns {
		if err := conn.WriteJSON(response); err != nil {
			log.Printf("[ConnManager] Failed to send batched events to tenant %s: %v", tenantID, err)
		}
	}
	log.Printf("[ConnManager] Flushed %d buffered events to %d connections for tenant %s", len(bufferCopy), len(conns), tenantID)
}

func (cm *ConnectionManager) RemoveConnection(tenantID string, conn *websocket.Conn) {
	cm.mu.Lock()
	defer cm.mu.Unlock()
	conns := cm.connections[tenantID]
	for i, c := range conns {
		if c == conn {
			cm.connections[tenantID] = append(conns[:i], conns[i+1:]...)
			break
		}
	}
	if len(cm.connections[tenantID]) == 0 {
		delete(cm.connections, tenantID)

		// Cleanup buffer and ticker
		cm.bufferMu.Lock()
		if ticker, exists := cm.flushTicker[tenantID]; exists {
			ticker.Stop()
			delete(cm.flushTicker, tenantID)
		}
		delete(cm.eventBuffer, tenantID)
		cm.bufferMu.Unlock()
	}
	log.Printf("[ConnManager] Removed connection for tenant %s. Remaining: %d", tenantID, len(cm.connections[tenantID]))
}

func (cm *ConnectionManager) BroadcastToTenant(tenantID string, event *models.Event) {
	cm.mu.RLock()
	conns := cm.connections[tenantID]
	cm.mu.RUnlock()

	if len(conns) == 0 {
		return
	}

	// Add event to buffer
	cm.bufferMu.Lock()
	cm.eventBuffer[tenantID] = append(cm.eventBuffer[tenantID], event)
	bufferLen := len(cm.eventBuffer[tenantID])
	cm.bufferMu.Unlock()

	// Flush if buffer reaches batch size
	if bufferLen >= batchSize {
		cm.flushBuffer(tenantID)
	}
}

type WebSocketHandler struct {
	eventRepo *repository.EventRepository
}

func NewWebSocketHandler(eventRepo *repository.EventRepository) *WebSocketHandler {
	return &WebSocketHandler{eventRepo: eventRepo}
}

type WSMessage struct {
	Type string                 `json:"type"` // "request" or "response"
	Data map[string]interface{} `json:"data,omitempty"`
}

type WSResponse struct {
	Type   string          `json:"type"` // "events", "error", "new_event"
	Events []*models.Event `json:"events,omitempty"`
	Event  *models.Event   `json:"event,omitempty"`
	Error  string          `json:"error,omitempty"`
}

// BroadcastEvent sends a new event to all connected WebSocket clients for a tenant
func BroadcastEvent(tenantID string, event *models.Event) {
	connManager.BroadcastToTenant(tenantID, event)
}

// HandleWebSocket handles WebSocket connections for event streaming
func (h *WebSocketHandler) HandleWebSocket(c *gin.Context) {
	tenant := c.MustGet("tenant").(*models.Tenant)

	conn, err := upgrader.Upgrade(c.Writer, c.Request, nil)
	if err != nil {
		log.Printf("[WS] Failed to upgrade connection for tenant %s: %v", tenant.ID, err)
		return
	}
	defer conn.Close()

	log.Printf("[WS] Client connected for tenant %s", tenant.ID)

	// Register connection
	connManager.AddConnection(tenant.ID, conn)
	defer connManager.RemoveConnection(tenant.ID, conn)

	// Send ping every 30 seconds to keep connection alive
	ticker := time.NewTicker(30 * time.Second)
	defer ticker.Stop()

	// Channel for graceful shutdown
	done := make(chan struct{})

	// Read messages from client
	go func() {
		defer close(done)
		for {
			var msg WSMessage
			err := conn.ReadJSON(&msg)
			if err != nil {
				if websocket.IsUnexpectedCloseError(err, websocket.CloseGoingAway, websocket.CloseAbnormalClosure) {
					log.Printf("[WS] Error reading message: %v", err)
				}
				return
			}

			// Handle different message types
			switch msg.Type {
			case "get_unseen":
				// Fetch unseen events
				limit := 50
				if limitVal, ok := msg.Data["limit"].(float64); ok {
					limit = int(limitVal)
				}

				events, err := h.eventRepo.GetUnseenEvents(tenant.ID, limit)
				if err != nil {
					log.Printf("[WS] Failed to fetch unseen events: %v", err)
					conn.WriteJSON(WSResponse{
						Type:  "error",
						Error: "Failed to fetch events",
					})
					continue
				}

				// Mark events as seen
				if len(events) > 0 {
					eventIDs := make([]string, len(events))
					for i, event := range events {
						eventIDs[i] = event.ID
					}
					if err := h.eventRepo.MarkAsSeen(eventIDs); err != nil {
						log.Printf("[WS] Failed to mark events as seen: %v", err)
					}
				}

				// Send events to client
				err = conn.WriteJSON(WSResponse{
					Type:   "events",
					Events: events,
				})
				if err != nil {
					log.Printf("[WS] Failed to send events: %v", err)
					return
				}

				log.Printf("[WS] Sent %d unseen events to tenant %s", len(events), tenant.ID)

			case "ping":
				// Respond with pong
				conn.WriteJSON(WSMessage{Type: "pong"})

			default:
				log.Printf("[WS] Unknown message type: %s", msg.Type)
			}
		}
	}()

	// Send periodic pings
	for {
		select {
		case <-done:
			log.Printf("[WS] Client disconnected for tenant %s", tenant.ID)
			return
		case <-ticker.C:
			// Send ping to keep connection alive
			if err := conn.WriteMessage(websocket.PingMessage, nil); err != nil {
				log.Printf("[WS] Failed to send ping: %v", err)
				return
			}
		}
	}
}
