package controllers

import (
	"depa-consent-backend/models"
	"depa-consent-backend/services"
	"depa-consent-backend/utils"
	"net/http"

	"github.com/gin-gonic/gin"
)

func Verify(c *gin.Context) {
	var req struct {
		ClientID string `json:"client_id"`
		UserID   string `json:"user_id" binding:"required,uuid"`
		AssetKey string `json:"asset_key" binding:"required"`
		Purpose  string `json:"purpose" binding:"required"`
		Action   string `json:"action" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "Invalid verification request")
		return
	}
	clientID := c.GetString("client_id")
	if req.ClientID != "" && req.ClientID != clientID {
		utils.ErrorResponse(c, http.StatusForbidden, "Client does not match the token")
		return
	}
	client := c.MustGet("client").(*models.Client)
	result, err := services.VerifyConsent(client, req.UserID, req.AssetKey, req.Purpose, req.Action)
	if err != nil {
		utils.ErrorResponse(c, http.StatusServiceUnavailable, "Could not verify consent")
		return
	}
	utils.SuccessResponse(c, result)
}
