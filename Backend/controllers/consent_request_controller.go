package controllers

import (
	"depa-consent-backend/models"
	"depa-consent-backend/services"
	"depa-consent-backend/utils"
	"errors"
	"net/http"
	"slices"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

func CreateConsentRequest(c *gin.Context) {
	org := c.GetString("organization_id")
	if c.GetString("user_type") != "institution_admin" || org == "" {
		utils.ErrorResponse(c, http.StatusForbidden, "An institution account is required")
		return
	}
	var body struct {
		models.ConsentRequest
		RecipientEmail string `json:"recipient_email"`
	}
	if err := c.ShouldBindJSON(&body); err != nil || len(body.AssetKeys) == 0 || len(body.Purposes) == 0 || len(body.Actions) == 0 {
		utils.ErrorResponse(c, http.StatusBadRequest, "Recipient, data fields, purpose, and actions are required")
		return
	}
	if body.ExpiresAt != nil && !body.ExpiresAt.After(time.Now()) {
		utils.ErrorResponse(c, http.StatusBadRequest, "Choose a future expiration date")
		return
	}
	req := body.ConsentRequest
	var recipient *models.User
	var err error
	if body.RecipientEmail != "" {
		recipient, err = models.GetUserByEmail(strings.TrimSpace(body.RecipientEmail))
	} else if _, parseErr := uuid.Parse(req.UserID); parseErr == nil {
		recipient, err = models.GetUserByID(req.UserID)
	}
	if err != nil || recipient == nil || recipient.Role() != "end_user" || recipient.Status != "active" {
		utils.ErrorResponse(c, http.StatusBadRequest, "Choose an active recipient account")
		return
	}
	assets, err := models.GetAssetsByOrg(org)
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, "Could not load organization assets")
		return
	}
	for _, key := range req.AssetKeys {
		if !slices.ContainsFunc(assets, func(asset models.Asset) bool { return asset.AssetKey == key }) {
			utils.ErrorResponse(c, http.StatusBadRequest, "Choose data fields from your organization’s catalog")
			return
		}
	}
	for _, purpose := range req.Purposes {
		if strings.TrimSpace(purpose) == "" {
			utils.ErrorResponse(c, http.StatusBadRequest, "Enter a purpose for access")
			return
		}
	}
	for _, action := range req.Actions {
		if !slices.Contains([]string{"read", "write", "share"}, action) {
			utils.ErrorResponse(c, http.StatusBadRequest, "Unknown access action")
			return
		}
	}
	req.UserID, req.RequesterID, req.RequesterType = recipient.ID, org, "organization"
	created, err := models.CreateConsentRequest(req)
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, "Could not save the request")
		return
	}
	services.PublishRequestCreated(created.UserID, created.ID, map[string]interface{}{"request_id": created.ID, "organization_id": org})
	utils.SuccessResponse(c, created)
}

func GetConsentRequestsByUser(c *gin.Context) {
	id := c.Param("user_id")
	if c.GetString("user_id") != id {
		utils.ErrorResponse(c, http.StatusForbidden, "You can only view your own requests")
		return
	}
	requests, err := models.GetConsentRequestsByUser(id)
	writeRequests(c, requests, err)
}

func GetConsentRequestsByRequester(c *gin.Context) {
	org := c.GetString("organization_id")
	if c.GetString("user_type") != "institution_admin" || org == "" {
		utils.ErrorResponse(c, http.StatusForbidden, "An institution account is required")
		return
	}
	requests, err := models.GetConsentRequestsByRequester(org, "organization")
	writeRequests(c, requests, err)
}

func GetConsentRequest(c *gin.Context) {
	if _, err := uuid.Parse(c.Param("id")); err != nil {
		utils.ErrorResponse(c, http.StatusNotFound, "Request not found")
		return
	}
	req, err := models.GetConsentRequestByID(c.Param("id"))
	if err != nil || (req.UserID != c.GetString("user_id") && !(req.RequesterType == "organization" &&
		req.RequesterID == c.GetString("organization_id") && c.GetString("user_type") == "institution_admin")) {
		utils.ErrorResponse(c, http.StatusNotFound, "Request not found")
		return
	}
	utils.SuccessResponse(c, req)
}

func ApproveConsentRequest(c *gin.Context) { respondToRequest(c, true) }
func RejectConsentRequest(c *gin.Context)  { respondToRequest(c, false) }

func respondToRequest(c *gin.Context, approve bool) {
	var body struct {
		Message string   `json:"response_message" binding:"max=1000"`
		Fields  []string `json:"approved_fields"`
	}
	if _, err := uuid.Parse(c.Param("id")); err != nil {
		utils.ErrorResponse(c, http.StatusNotFound, "Request not found")
		return
	}
	if c.GetString("user_type") != "end_user" {
		utils.ErrorResponse(c, http.StatusForbidden, "Only recipients can decide")
		return
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "Invalid decision")
		return
	}
	req, err := models.RespondToConsentRequest(c.Request.Context(), c.Param("id"), c.GetString("user_id"), body.Message, approve, body.Fields)
	switch {
	case errors.Is(err, pgx.ErrNoRows):
		utils.ErrorResponse(c, http.StatusNotFound, "Request not found")
	case errors.Is(err, models.ErrRequestUnavailable):
		utils.ErrorResponse(c, http.StatusConflict, "This request is no longer pending")
	case errors.Is(err, models.ErrInvalidSelection):
		utils.ErrorResponse(c, http.StatusBadRequest, err.Error())
	case err != nil:
		utils.ErrorResponse(c, http.StatusInternalServerError, "Could not save the decision")
	default:
		data := map[string]interface{}{"request_id": req.ID, "organization_id": req.RequesterID}
		if approve {
			services.PublishRequestApproved(req.UserID, req.ID, data)
		} else {
			services.PublishRequestRejected(req.UserID, req.ID, data)
		}
		utils.SuccessResponse(c, req)
	}
}

func writeRequests(c *gin.Context, requests []models.ConsentRequest, err error) {
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, "Could not load requests")
		return
	}
	utils.SuccessResponse(c, gin.H{"requests": requests, "count": len(requests)})
}

func GetPendingConsentRequests(c *gin.Context) {
	requests, err := models.GetPendingConsentRequests()
	writeRequests(c, requests, err)
}

func ExpireConsentRequests(c *gin.Context) {
	if err := models.ExpireConsentRequests(); err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, "Could not expire requests")
		return
	}
	utils.SuccessResponse(c, gin.H{"message": "Expired consent requests have been processed"})
}
