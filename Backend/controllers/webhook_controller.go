package controllers

import (
	"depa-consent-backend/models"
	"depa-consent-backend/services"
	"depa-consent-backend/utils"
	"github.com/google/uuid"
	"net/http"

	"github.com/gin-gonic/gin"
)

// CreateWebhook creates a new webhook
func CreateWebhook(c *gin.Context) {
	var body struct {
		models.Webhook
		Secret string `json:"secret"`
	}
	req := &body.Webhook
	if err := c.ShouldBindJSON(&body); err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "Invalid request")
		return
	}

	// Validate required fields
	if _, err := uuid.Parse(req.OrganizationID); err != nil || !services.WebhookURLAllowed(req.URL) {
		utils.ErrorResponse(c, http.StatusBadRequest, "An approved HTTPS webhook destination and organization ID are required")
		return
	}

	if len(req.EventTypes) == 0 {
		utils.ErrorResponse(c, http.StatusBadRequest, "At least one event type is required")
		return
	}

	req.Secret = body.Secret
	created, err := models.CreateWebhook(*req)
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, err.Error())
		return
	}

	utils.SuccessResponse(c, created)
}

// GetWebhooks retrieves webhooks for an organization
func GetWebhooks(c *gin.Context) {
	orgID := c.Query("organization_id")
	if orgID == "" {
		utils.ErrorResponse(c, http.StatusBadRequest, "Organization ID is required")
		return
	}

	webhooks, err := models.GetWebhooksByOrganization(orgID)
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, err.Error())
		return
	}

	utils.SuccessResponse(c, map[string]interface{}{
		"webhooks": webhooks,
		"count":    len(webhooks),
	})
}

// DeleteWebhook deletes a webhook
func DeleteWebhook(c *gin.Context) {
	id := c.Param("id")
	if id == "" {
		utils.ErrorResponse(c, http.StatusBadRequest, "Webhook ID is required")
		return
	}

	err := models.DeleteWebhook(id)
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, err.Error())
		return
	}

	utils.SuccessResponse(c, map[string]interface{}{
		"message": "Webhook deleted successfully",
	})
}

// GetWebhookDeliveries retrieves webhook delivery history
func GetWebhookDeliveries(c *gin.Context) {
	id := c.Param("id")
	if _, err := uuid.Parse(id); err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "Invalid webhook ID")
		return
	}
	deliveries, err := models.ListWebhookDeliveries(c.Request.Context(), id)
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, "Could not list deliveries")
		return
	}
	utils.SuccessResponse(c, gin.H{"deliveries": deliveries, "count": len(deliveries)})
}

func RetryWebhookDelivery(c *gin.Context) {
	id := c.Param("delivery_id")
	if _, err := uuid.Parse(id); err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "Invalid delivery ID")
		return
	}
	requeued, err := models.RequeueWebhookDelivery(c.Request.Context(), id)
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, "Could not queue retry")
		return
	}
	if !requeued {
		utils.ErrorResponse(c, http.StatusConflict, "Only failed deliveries can be retried")
		return
	}
	utils.SuccessResponse(c, gin.H{"status": "pending"})
}

func TestWebhook(c *gin.Context) {
	id := c.Param("id")
	if _, err := uuid.Parse(id); err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "Invalid webhook ID")
		return
	}
	delivery, err := models.QueueWebhookTest(c.Request.Context(), id)
	if err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "Could not queue a test for this webhook")
		return
	}
	utils.SuccessResponse(c, delivery)
}
