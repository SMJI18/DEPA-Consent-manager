package controllers

import (
	"depa-consent-backend/models"
	"depa-consent-backend/utils"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
)

func PrivacyDashboard(c *gin.Context) {
	grantsOffset, err := strconv.Atoi(c.DefaultQuery("grants_offset", "0"))
	historyOffset, historyErr := strconv.Atoi(c.DefaultQuery("history_offset", "0"))
	if err != nil || historyErr != nil || grantsOffset < 0 || historyOffset < 0 {
		utils.ErrorResponse(c, http.StatusBadRequest, "Invalid privacy dashboard offset")
		return
	}
	const pageSize = 30
	ctx, id := c.Request.Context(), c.GetString("user_id")
	grants, err := models.PrivacyGrants(ctx, id, pageSize+1, grantsOffset)
	if err != nil {
		utils.ErrorResponse(c, http.StatusServiceUnavailable, "Could not load permissions")
		return
	}
	history, err := models.AuthorizationHistory(ctx, id, pageSize+1, historyOffset)
	if err != nil {
		utils.ErrorResponse(c, http.StatusServiceUnavailable, "Could not load authorization history")
		return
	}
	utils.SuccessResponse(c, gin.H{"grants": grants[:min(pageSize, len(grants))], "history": history[:min(pageSize, len(history))],
		"more_grants": len(grants) > pageSize, "more_history": len(history) > pageSize, "limit": pageSize})
}

func ExportPrivacy(c *gin.Context) {
	ctx, id := c.Request.Context(), c.GetString("user_id")
	requests, err := models.GetConsentRequestsByUser(id)
	if err != nil {
		utils.ErrorResponse(c, http.StatusServiceUnavailable, "Could not export consent requests")
		return
	}
	receipts := make([]*models.ConsentReceipt, 0)
	for i := range requests {
		requests[i].Attributes = nil
		if requests[i].Status == "approved" {
			receipt, err := models.GetConsentReceipt(ctx, requests[i].ID, actorFor(c))
			if err != nil {
				utils.ErrorResponse(c, http.StatusServiceUnavailable, "Could not export receipts")
				return
			}
			receipt.FieldDetails = nil
			receipts = append(receipts, receipt)
		}
	}
	grants, err := models.PrivacyGrants(ctx, id, 0, 0)
	if err != nil {
		utils.ErrorResponse(c, http.StatusServiceUnavailable, "Could not export permissions")
		return
	}
	history, err := models.AuthorizationHistory(ctx, id, 0, 0)
	if err != nil {
		utils.ErrorResponse(c, http.StatusServiceUnavailable, "Could not export authorization history")
		return
	}
	c.Header("Content-Disposition", "attachment; filename=depa-consent-export.json")
	utils.SuccessResponse(c, gin.H{"version": 1, "exported_at": time.Now().UTC(),
		"requests": requests, "grants": grants, "receipts": receipts, "authorization_history": history})
}
