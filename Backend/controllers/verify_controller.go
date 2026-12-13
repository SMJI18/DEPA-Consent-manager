package controllers

import (
	"depa-consent-backend/models"
	"depa-consent-backend/utils"
	"net/http"

	"github.com/gin-gonic/gin"
)

func Verify(c *gin.Context) {
	var req struct {
		ClientID string `json:"client_id"`
		UserID   string `json:"user_id" binding:"required,uuid"`
		AssetKey string `json:"asset_key" binding:"required,max=150"`
		Purpose  string `json:"purpose" binding:"required,max=150"`
		Action   string `json:"action" binding:"required,oneof=read write share"`
		GrantID  string `json:"grant_id" binding:"omitempty,uuid"`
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
	result, err := models.VerifyGrant(c.Request.Context(), client, req.UserID, req.AssetKey, req.Purpose, req.Action, req.GrantID, actorFor(c))
	if err != nil {
		utils.ErrorResponse(c, http.StatusServiceUnavailable, "Could not verify consent")
		return
	}
	utils.SuccessResponse(c, result)
}
