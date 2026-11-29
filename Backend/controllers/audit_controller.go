package controllers

import (
	"depa-consent-backend/models"
	"depa-consent-backend/utils"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

func GetAuditLogs(c *gin.Context) {
	// Parse query parameters
	limitStr := c.DefaultQuery("limit", "100")
	offsetStr := c.DefaultQuery("offset", "0")
	actor := c.Query("actor")
	action := c.Query("action")

	limit, err := strconv.Atoi(limitStr)
	if err != nil {
		limit = 100
	}

	offset, err := strconv.Atoi(offsetStr)
	if err != nil {
		offset = 0
	}

	if c.GetString("user_type") != "system_admin" {
		actor = "user:" + c.GetString("user_id")
	}
	limit = min(max(limit, 1), 100)
	offset = max(offset, 0)
	logs, err := models.GetAuditLogs(limit, offset, actor, action)
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, "Could not load activity")
		return
	}
	utils.SuccessResponse(c, gin.H{"logs": logs, "count": len(logs), "limit": limit, "offset": offset})
}

// VerifyAuditChain verifies the integrity of the audit log chain
func VerifyAuditChain(c *gin.Context) {
	isValid, err := models.VerifyAuditChain()
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, err.Error())
		return
	}

	utils.SuccessResponse(c, map[string]interface{}{
		"chain_valid": isValid,
		"message":     "Audit chain integrity verification completed",
	})
}
