package controllers

import (
	"depa-consent-backend/services"
	"depa-consent-backend/utils"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

// HandleWebSocket handles WebSocket connections for real-time updates
func HandleWebSocket(c *gin.Context) {
	services.HandleWebSocket(c)
}

// GetRecentEvents returns recent events for a user or client
func GetRecentEvents(c *gin.Context) {
	userID := c.Query("user_id")
	clientID := c.Query("client_id")
	limitStr := c.DefaultQuery("limit", "50")

	limit, err := strconv.Atoi(limitStr)
	if err != nil {
		limit = 50
	}

	// Create filter based on query parameters
	filter := services.EventFilter{}

	if userID != "" {
		filter.UserID = &userID
	}

	if clientID != "" {
		filter.ClientID = &clientID
	}

	// Parse event types if provided
	eventTypesParam := c.Query("event_types")
	if eventTypesParam != "" {
		// You can implement parsing of comma-separated event types here
		// For now, we'll get all events
	}

	eventBus := services.GetEventBus()
	events := eventBus.GetRecentEvents(filter, limit)

	utils.SuccessResponse(c, map[string]interface{}{
		"events": events,
		"count":  len(events),
		"limit":  limit,
	})
}

// SendRealtimeNotification sends a real-time notification to a user
func SendRealtimeNotification(c *gin.Context) {
	var req struct {
		UserID  string                 `json:"user_id" binding:"required"`
		Type    string                 `json:"type" binding:"required"`
		Title   string                 `json:"title" binding:"required"`
		Message string                 `json:"message" binding:"required"`
		Data    map[string]interface{} `json:"data"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "Invalid request")
		return
	}

	// Create notification message
	message := services.WebSocketMessage{
		Type: "notification",
		Data: map[string]interface{}{
			"notification_type": req.Type,
			"title":             req.Title,
			"message":           req.Message,
			"data":              req.Data,
		},
	}

	// Send to user
	hub := services.GetWebSocketHub()
	hub.SendToUser(req.UserID, message)

	utils.SuccessResponse(c, map[string]interface{}{
		"message": "Notification sent successfully",
	})
}

// GetWebSocketStats returns WebSocket connection statistics
func GetWebSocketStats(c *gin.Context) {
	// You would need to add methods to get stats from the hub
	// For now, return basic info
	utils.SuccessResponse(c, map[string]interface{}{
		"message": "WebSocket service is running",
		"status":  "active",
	})
}

// TestWebSocket sends a test message to all connected clients
func TestWebSocket(c *gin.Context) {
	var req struct {
		Message string `json:"message"`
		Type    string `json:"type"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		req.Message = "Test message from DEPA Consent Manager"
		req.Type = "test"
	}

	// Create test event
	event := services.Event{
		Type:   services.EventType(req.Type),
		Source: "admin_test",
		Data: map[string]interface{}{
			"message": req.Message,
			"test":    true,
		},
	}

	// Publish event
	eventBus := services.GetEventBus()
	eventBus.PublishEvent(event)

	utils.SuccessResponse(c, map[string]interface{}{
		"message": "Test event published successfully",
	})
}
