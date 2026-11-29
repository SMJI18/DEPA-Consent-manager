package controllers

import (
	"depa-consent-backend/models"
	"depa-consent-backend/services"
	"depa-consent-backend/utils"
	"errors"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"net/http"

	"github.com/gin-gonic/gin"
)

// CreateConsent accepts a consent payload, enriches it (region, TCString)
// via services and persists the record.
func CreateConsent(c *gin.Context) {
	var req models.Consent
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "Invalid request")
		return
	}
	req.UserID, req.Status = c.GetString("user_id"), "granted"
	ip := c.ClientIP()
	created, err := services.CreateConsent(req, ip)
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, err.Error())
		return
	}
	utils.SuccessResponse(c, created)
}

func RevokeConsent(c *gin.Context) {
	id := c.Param("id")
	if _, err := uuid.Parse(id); err != nil {
		utils.ErrorResponse(c, http.StatusNotFound, "Consent not found")
		return
	}
	consent, err := services.RevokeConsentByID(id, c.GetString("user_id"))
	if errors.Is(err, pgx.ErrNoRows) {
		utils.ErrorResponse(c, http.StatusNotFound, "Consent not found")
		return
	}
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, err.Error())
		return
	}
	utils.SuccessResponse(c, consent)
}

// GetCMPConfig returns vendor and purpose lists to power the frontend CMP UI.
func GetCMPConfig(c *gin.Context) {
	cfg, err := models.GetCMPConfig()
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, "Could not load consent configuration")
		return
	}
	utils.SuccessResponse(c, cfg)
}
