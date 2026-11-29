package services

import (
	"encoding/json"
	"log"
	"net/http"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"
)

// WebSocketConnection represents a WebSocket connection
type WebSocketConnection struct {
	ID       string
	UserID   string
	ClientID string
	Conn     *websocket.Conn
	Send     chan []byte
	Hub      *WebSocketHub
}

// WebSocketHub manages all WebSocket connections
type WebSocketHub struct {
	connections map[string]*WebSocketConnection
	register    chan *WebSocketConnection
	unregister  chan *WebSocketConnection
	broadcast   chan []byte
	mutex       sync.RWMutex
}

// WebSocketMessage represents a message sent over WebSocket
type WebSocketMessage struct {
	Type      string                 `json:"type"`
	EventType string                 `json:"event_type,omitempty"`
	Data      map[string]interface{} `json:"data"`
	Timestamp time.Time              `json:"timestamp"`
}

var (
	wsHub     *WebSocketHub
	wsOnce    sync.Once
	upgrader  = websocket.Upgrader{
		CheckOrigin: func(r *http.Request) bool {
			// Allow connections from any origin in development
			// In production, you should validate the origin
			return true
		},
		ReadBufferSize:  1024,
		WriteBufferSize: 1024,
	}
)

// GetWebSocketHub returns the singleton WebSocket hub
func GetWebSocketHub() *WebSocketHub {
	wsOnce.Do(func() {
		wsHub = &WebSocketHub{
			connections: make(map[string]*WebSocketConnection),
			register:    make(chan *WebSocketConnection),
			unregister:  make(chan *WebSocketConnection),
			broadcast:   make(chan []byte, 256),
		}
		
		go wsHub.run()
		wsHub.subscribeToEvents()
	})
	return wsHub
}

// run starts the WebSocket hub
func (h *WebSocketHub) run() {
	for {
		select {
		case conn := <-h.register:
			h.mutex.Lock()
			h.connections[conn.ID] = conn
			h.mutex.Unlock()
			log.Printf("WebSocket client connected: %s (user: %s)", conn.ID, conn.UserID)
			
			// Send welcome message
			welcome := WebSocketMessage{
				Type:      "welcome",
				Data:      map[string]interface{}{"message": "Connected to DEPA Consent Manager"},
				Timestamp: time.Now().UTC(),
			}
			h.sendToConnection(conn, welcome)

		case conn := <-h.unregister:
			h.mutex.Lock()
			if _, ok := h.connections[conn.ID]; ok {
				delete(h.connections, conn.ID)
				close(conn.Send)
			}
			h.mutex.Unlock()
			log.Printf("WebSocket client disconnected: %s", conn.ID)

		case message := <-h.broadcast:
			h.mutex.RLock()
			for _, conn := range h.connections {
				select {
				case conn.Send <- message:
				default:
					close(conn.Send)
					delete(h.connections, conn.ID)
				}
			}
			h.mutex.RUnlock()
		}
	}
}

// subscribeToEvents subscribes to the event bus for real-time updates
func (h *WebSocketHub) subscribeToEvents() {
	eventBus := GetEventBus()
	subscriber := eventBus.Subscribe("websocket_hub", EventFilter{
		EventTypes: []EventType{
			ConsentCreated, ConsentRevoked, ConsentVerified,
			RequestCreated, RequestApproved, RequestRejected,
			ArtifactCreated, ArtifactRevoked,
		},
	})

	go func() {
		for event := range subscriber.Channel {
			h.broadcastEvent(event)
		}
	}()
}

// broadcastEvent broadcasts an event to relevant WebSocket connections
func (h *WebSocketHub) broadcastEvent(event Event) {
	message := WebSocketMessage{
		Type:      "event",
		EventType: string(event.Type),
		Data:      event.Data,
		Timestamp: event.Timestamp,
	}

	messageBytes, err := json.Marshal(message)
	if err != nil {
		log.Printf("Failed to marshal WebSocket message: %v", err)
		return
	}

	h.mutex.RLock()
	defer h.mutex.RUnlock()

	// Send to relevant connections based on user ID
	for _, conn := range h.connections {
		shouldSend := false
		
		// Send to user if event is for them
		if event.UserID != nil && conn.UserID == *event.UserID {
			shouldSend = true
		}
		
		// Send to client if event is from them
		if event.ClientID != nil && conn.ClientID == *event.ClientID {
			shouldSend = true
		}
		
		// Send admin events to admin users (you can add admin check here)
		if conn.UserID != "" {
			shouldSend = true // For now, send all events to all authenticated users
		}

		if shouldSend {
			select {
			case conn.Send <- messageBytes:
			default:
				// Connection is blocked, close it
				close(conn.Send)
				delete(h.connections, conn.ID)
			}
		}
	}
}

// sendToConnection sends a message to a specific connection
func (h *WebSocketHub) sendToConnection(conn *WebSocketConnection, message WebSocketMessage) {
	messageBytes, err := json.Marshal(message)
	if err != nil {
		log.Printf("Failed to marshal WebSocket message: %v", err)
		return
	}

	select {
	case conn.Send <- messageBytes:
	default:
		close(conn.Send)
		h.mutex.Lock()
		delete(h.connections, conn.ID)
		h.mutex.Unlock()
	}
}

// SendToUser sends a message to all connections for a specific user
func (h *WebSocketHub) SendToUser(userID string, message WebSocketMessage) {
	messageBytes, err := json.Marshal(message)
	if err != nil {
		log.Printf("Failed to marshal WebSocket message: %v", err)
		return
	}

	h.mutex.RLock()
	defer h.mutex.RUnlock()

	for _, conn := range h.connections {
		if conn.UserID == userID {
			select {
			case conn.Send <- messageBytes:
			default:
				close(conn.Send)
				delete(h.connections, conn.ID)
			}
		}
	}
}

// HandleWebSocket handles WebSocket upgrade requests
func HandleWebSocket(c *gin.Context) {
	// Get user/client info from query params or headers
	userID := c.Query("user_id")
	clientID := c.Query("client_id")
	
	// In production, you should validate the user/client authentication here
	
	conn, err := upgrader.Upgrade(c.Writer, c.Request, nil)
	if err != nil {
		log.Printf("WebSocket upgrade failed: %v", err)
		return
	}

	wsConn := &WebSocketConnection{
		ID:       generateConnectionID(),
		UserID:   userID,
		ClientID: clientID,
		Conn:     conn,
		Send:     make(chan []byte, 256),
		Hub:      GetWebSocketHub(),
	}

	wsConn.Hub.register <- wsConn

	// Start goroutines for reading and writing
	go wsConn.writePump()
	go wsConn.readPump()
}

// readPump handles reading from the WebSocket connection
func (c *WebSocketConnection) readPump() {
	defer func() {
		c.Hub.unregister <- c
		c.Conn.Close()
	}()

	c.Conn.SetReadLimit(512)
	c.Conn.SetReadDeadline(time.Now().Add(60 * time.Second))
	c.Conn.SetPongHandler(func(string) error {
		c.Conn.SetReadDeadline(time.Now().Add(60 * time.Second))
		return nil
	})

	for {
		_, message, err := c.Conn.ReadMessage()
		if err != nil {
			if websocket.IsUnexpectedCloseError(err, websocket.CloseGoingAway, websocket.CloseAbnormalClosure) {
				log.Printf("WebSocket error: %v", err)
			}
			break
		}

		// Handle incoming messages (ping, subscription changes, etc.)
		c.handleMessage(message)
	}
}

// writePump handles writing to the WebSocket connection
func (c *WebSocketConnection) writePump() {
	ticker := time.NewTicker(54 * time.Second)
	defer func() {
		ticker.Stop()
		c.Conn.Close()
	}()

	for {
		select {
		case message, ok := <-c.Send:
			c.Conn.SetWriteDeadline(time.Now().Add(10 * time.Second))
			if !ok {
				c.Conn.WriteMessage(websocket.CloseMessage, []byte{})
				return
			}

			w, err := c.Conn.NextWriter(websocket.TextMessage)
			if err != nil {
				return
			}
			w.Write(message)

			// Add queued messages to the current message
			n := len(c.Send)
			for i := 0; i < n; i++ {
				w.Write([]byte{'\n'})
				w.Write(<-c.Send)
			}

			if err := w.Close(); err != nil {
				return
			}

		case <-ticker.C:
			c.Conn.SetWriteDeadline(time.Now().Add(10 * time.Second))
			if err := c.Conn.WriteMessage(websocket.PingMessage, nil); err != nil {
				return
			}
		}
	}
}

// handleMessage handles incoming WebSocket messages
func (c *WebSocketConnection) handleMessage(message []byte) {
	var msg map[string]interface{}
	if err := json.Unmarshal(message, &msg); err != nil {
		log.Printf("Failed to unmarshal WebSocket message: %v", err)
		return
	}

	msgType, ok := msg["type"].(string)
	if !ok {
		return
	}

	switch msgType {
	case "ping":
		response := WebSocketMessage{
			Type:      "pong",
			Data:      map[string]interface{}{"message": "pong"},
			Timestamp: time.Now().UTC(),
		}
		c.Hub.sendToConnection(c, response)
	
	case "subscribe":
		// Handle subscription changes
		log.Printf("WebSocket subscription change from %s", c.ID)
	
	default:
		log.Printf("Unknown WebSocket message type: %s", msgType)
	}
}

// generateConnectionID generates a unique connection ID
func generateConnectionID() string {
	return time.Now().Format("20060102150405") + "-" + randomString(8)
}

// randomString generates a random string of given length
func randomString(length int) string {
	const charset = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
	b := make([]byte, length)
	for i := range b {
		b[i] = charset[time.Now().UnixNano()%int64(len(charset))]
	}
	return string(b)
}