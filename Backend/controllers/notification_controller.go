package controllers

import (
	"depa-consent-backend/models"
	"depa-consent-backend/services"
	"depa-consent-backend/utils"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

// SendNotification sends a notification to a user
func SendNotification(c *gin.Context) {
	var req models.Notification
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "Invalid request")
		return
	}

	// Validate required fields
	if req.RecipientID == "" || req.Title == "" || req.Message == "" {
		utils.ErrorResponse(c, http.StatusBadRequest, "Recipient ID, title, and message are required")
		return
	}

	ns := services.GetNotificationService()
	err := ns.SendNotification(req)
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, err.Error())
		return
	}

	utils.SuccessResponse(c, map[string]interface{}{
		"message": "Notification queued",
	})
}

// GetNotifications retrieves notifications for a user
func GetNotifications(c *gin.Context) {
	recipientID := c.Param("recipient_id")
	if recipientID == "" {
		utils.ErrorResponse(c, http.StatusBadRequest, "Recipient ID is required")
		return
	}

	limitStr := c.DefaultQuery("limit", "50")
	limit, err := strconv.Atoi(limitStr)
	if err != nil {
		limit = 50
	}

	notifications, err := models.GetNotificationsByRecipient(recipientID, limit)
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, err.Error())
		return
	}

	utils.SuccessResponse(c, map[string]interface{}{
		"notifications": notifications,
		"count":         len(notifications),
	})
}

// MarkNotificationAsRead marks a notification as read
func MarkNotificationAsRead(c *gin.Context) {
	id := c.Param("id")
	if id == "" {
		utils.ErrorResponse(c, http.StatusBadRequest, "Notification ID is required")
		return
	}

	err := models.MarkNotificationAsRead(id)
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, err.Error())
		return
	}

	utils.SuccessResponse(c, map[string]interface{}{
		"message": "Notification marked as read",
	})
}

// CreateNotificationTemplate creates a new notification template
func CreateNotificationTemplate(c *gin.Context) {
	var req models.NotificationTemplate
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "Invalid request")
		return
	}

	// Validate required fields
	if req.Name == "" || req.Type == "" || req.Subject == "" || req.Body == "" {
		utils.ErrorResponse(c, http.StatusBadRequest, "Name, type, subject, and body are required")
		return
	}

	created, err := models.CreateNotificationTemplate(req)
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, err.Error())
		return
	}

	utils.SuccessResponse(c, created)
}

// GetNotificationTemplate retrieves a notification template
func GetNotificationTemplate(c *gin.Context) {
	id := c.Param("id")
	if id == "" {
		utils.ErrorResponse(c, http.StatusBadRequest, "Template ID is required")
		return
	}

	template, err := models.GetNotificationTemplate(id)
	if err != nil {
		utils.ErrorResponse(c, http.StatusNotFound, "Template not found")
		return
	}

	utils.SuccessResponse(c, template)
}

// UpdateNotificationPreferences updates user notification preferences
func UpdateNotificationPreferences(c *gin.Context) {
	userID := c.Param("user_id")
	if userID == "" {
		utils.ErrorResponse(c, http.StatusBadRequest, "User ID is required")
		return
	}

	var req []models.NotificationPreference
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "Invalid request")
		return
	}

	// Update each preference
	for _, pref := range req {
		pref.UserID = userID
		_, err := models.CreateNotificationPreference(pref)
		if err != nil {
			utils.ErrorResponse(c, http.StatusInternalServerError, err.Error())
			return
		}
	}

	utils.SuccessResponse(c, map[string]interface{}{
		"message": "Notification preferences updated successfully",
	})
}

// GetNotificationPreferences retrieves user notification preferences
func GetNotificationPreferences(c *gin.Context) {
	userID := c.Param("user_id")
	if userID == "" {
		utils.ErrorResponse(c, http.StatusBadRequest, "User ID is required")
		return
	}

	preferences, err := models.GetNotificationPreferences(userID)
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, err.Error())
		return
	}

	// If no preferences exist, return default preferences
	if len(preferences) == 0 {
		defaultPreferences := []models.NotificationPreference{
			{
				UserID:           userID,
				NotificationType: models.NotificationTypeEmail,
				EventTypes:       []string{"consent_created", "consent_revoked", "request_approved", "request_rejected"},
				Enabled:          true,
			},
			{
				UserID:           userID,
				NotificationType: models.NotificationTypeInApp,
				EventTypes:       []string{"*"},
				Enabled:          true,
			},
		}
		preferences = defaultPreferences
	}

	utils.SuccessResponse(c, map[string]interface{}{
		"preferences": preferences,
		"count":       len(preferences),
	})
}

// SendBulkNotification sends notifications to multiple recipients
func SendBulkNotification(c *gin.Context) {
	var req struct {
		RecipientIDs []string            `json:"recipient_ids" binding:"required"`
		Notification models.Notification `json:"notification" binding:"required"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "Invalid request")
		return
	}

	if len(req.RecipientIDs) == 0 {
		utils.ErrorResponse(c, http.StatusBadRequest, "At least one recipient ID is required")
		return
	}

	ns := services.GetNotificationService()
	err := ns.SendBulkNotification(req.RecipientIDs, req.Notification)
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, err.Error())
		return
	}

	utils.SuccessResponse(c, map[string]interface{}{
		"message":         "Bulk notifications queued",
		"recipient_count": len(req.RecipientIDs),
	})
}

// SendTemplateNotification sends a notification using a template
func SendTemplateNotification(c *gin.Context) {
	var req struct {
		TemplateID  string                 `json:"template_id" binding:"required"`
		RecipientID string                 `json:"recipient_id" binding:"required"`
		Data        map[string]interface{} `json:"data"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "Invalid request")
		return
	}

	ns := services.GetNotificationService()
	err := ns.CreateNotificationFromTemplate(req.TemplateID, req.RecipientID, req.Data)
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, err.Error())
		return
	}

	utils.SuccessResponse(c, map[string]interface{}{
		"message": "Template notification queued",
	})
}

// GetNotificationStats returns notification statistics
func GetNotificationStats(c *gin.Context) {
	stats, err := models.NotificationStats(c.Request.Context())
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, "Could not load notification statistics")
		return
	}
	utils.SuccessResponse(c, stats)
}

// TestNotification sends a test notification
func TestNotification(c *gin.Context) {
	var req struct {
		Type        models.NotificationType `json:"type" binding:"required"`
		RecipientID string                  `json:"recipient_id" binding:"required"`
		Channel     string                  `json:"channel"`
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "Invalid request")
		return
	}

	notification := models.Notification{
		Type:          req.Type,
		RecipientID:   req.RecipientID,
		RecipientType: "user",
		Title:         "Test Notification",
		Message:       "This is a test notification from the DEPA Consent Manager.",
		Channel:       req.Channel,
		Priority:      models.NotificationPriorityLow,
		Data: map[string]interface{}{
			"test": true,
		},
	}

	ns := services.GetNotificationService()
	err := ns.SendNotification(notification)
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, err.Error())
		return
	}

	utils.SuccessResponse(c, map[string]interface{}{
		"message": "Test notification queued",
	})
}

// GetNotificationTemplates retrieves all notification templates
func GetNotificationTemplates(c *gin.Context) {
	templates, err := models.ListNotificationTemplates(c.Request.Context())
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, "Could not load templates")
		return
	}
	utils.SuccessResponse(c, gin.H{"templates": templates, "count": len(templates)})
}
