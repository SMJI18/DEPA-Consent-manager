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
	prepareConsentRequest(c, false)
}

func PreviewConsentRequest(c *gin.Context) {
	prepareConsentRequest(c, true)
}

func prepareConsentRequest(c *gin.Context, preview bool) {
	org := c.GetString("organization_id")
	if c.GetString("user_type") != "institution_admin" || org == "" {
		utils.ErrorResponse(c, http.StatusForbidden, "An institution account is required")
		return
	}
	var body struct {
		models.ConsentRequest
		RecipientEmail string `json:"recipient_email"`
		TemplateID     string `json:"template_id" binding:"omitempty,uuid"`
	}
	if err := c.ShouldBindJSON(&body); err != nil || len(body.AssetKeys) == 0 || len(body.Purposes) == 0 || len(body.Actions) == 0 {
		utils.ErrorResponse(c, http.StatusBadRequest, "Recipient, data fields, purpose, and actions are required")
		return
	}
	if body.ExpiresAt != nil && (!body.ExpiresAt.After(time.Now()) || body.ExpiresAt.After(time.Now().AddDate(0, 0, 90))) {
		utils.ErrorResponse(c, http.StatusBadRequest, "Choose a review deadline within 90 days")
		return
	}
	if len(body.AssetKeys) > 50 || len(body.Purposes) > 10 || len(body.Actions) > 3 || len(body.RequestMessage) > 1000 ||
		(body.ValidityDays != nil && (*body.ValidityDays < 1 || *body.ValidityDays > 365)) ||
		(body.RenewalOf != nil && uuid.Validate(*body.RenewalOf) != nil) {
		utils.ErrorResponse(c, http.StatusBadRequest, "Invalid request scope or validity period")
		return
	}
	req := body.ConsentRequest
	req.Attributes = map[string]interface{}{}
	req.RequestMessage = strings.TrimSpace(req.RequestMessage)
	if req.ValidityDays == nil {
		defaultDays := 7
		req.ValidityDays = &defaultDays
	}
	var recipient *models.User
	var err error
	if body.RecipientEmail != "" {
		recipient, err = models.GetUserByEmail(c.Request.Context(), strings.TrimSpace(body.RecipientEmail))
	} else if _, parseErr := uuid.Parse(req.UserID); parseErr == nil {
		recipient, err = models.GetUserByID(req.UserID)
	}
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		utils.ErrorResponse(c, http.StatusServiceUnavailable, "Could not check the recipient account")
		return
	}
	if recipient == nil || recipient.Role() != "end_user" || recipient.Status != "active" {
		utils.ErrorResponse(c, http.StatusBadRequest, "Choose an active recipient account")
		return
	}
	eligible, err := models.AccountCanSignIn(c.Request.Context(), recipient.ID)
	if err != nil {
		utils.ErrorResponse(c, http.StatusServiceUnavailable, "Could not check the recipient account")
		return
	}
	if !eligible {
		utils.ErrorResponse(c, http.StatusBadRequest, "Choose an active recipient account")
		return
	}
	assets, err := models.GetAssetsByOrg(org)
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, "Could not load organization assets")
		return
	}
	if body.TemplateID != "" {
		templates, err := models.GetConsentTemplates()
		if err != nil {
			utils.ErrorResponse(c, http.StatusServiceUnavailable, "Could not load the request template")
			return
		}
		index := slices.IndexFunc(templates, func(t models.ConsentTemplate) bool { return t.ID == body.TemplateID })
		if index < 0 {
			utils.ErrorResponse(c, http.StatusBadRequest, "Choose an available template")
			return
		}
		for _, key := range templates[index].Attributes {
			if !slices.ContainsFunc(assets, func(asset models.Asset) bool { return asset.AssetKey == key }) {
				utils.ErrorResponse(c, http.StatusBadRequest, "The template refers to fields outside your catalog")
				return
			}
		}
		req.Attributes = map[string]interface{}{"template_id": body.TemplateID, "template_name": templates[index].Name}
	}
	fieldDetails := make(map[string]map[string]interface{})
	for _, key := range req.AssetKeys {
		index := slices.IndexFunc(assets, func(asset models.Asset) bool { return asset.AssetKey == key })
		if index < 0 {
			utils.ErrorResponse(c, http.StatusBadRequest, "Choose data fields from your organization’s catalog")
			return
		}
		asset := assets[index]
		sensitive := asset.SensitivityLevel >= 3
		if sensitive && (*req.ValidityDays > 30 || req.RequestMessage == "" || slices.Contains(req.Actions, "write") || slices.Contains(req.Actions, "share")) {
			utils.ErrorResponse(c, http.StatusBadRequest, "High-sensitivity fields require a justification, read-only access, and a duration of at most 30 days")
			return
		}
		fieldDetails[key] = map[string]interface{}{"label": asset.Description, "sensitive": sensitive}
	}
	req.Attributes["field_details"] = fieldDetails
	for index, purpose := range req.Purposes {
		req.Purposes[index] = strings.TrimSpace(purpose)
		if req.Purposes[index] == "" || len(purpose) > 150 {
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
	if preview {
		utils.SuccessResponse(c, gin.H{"request": req, "policy": "High-sensitivity fields require read-only access for up to 30 days and a justification.",
			"recipient": recipient.FullName})
		return
	}
	created, err := models.CreateAuditedConsentRequest(c.Request.Context(), req, actorFor(c))
	if errors.Is(err, models.ErrDuplicateRequest) {
		utils.ErrorResponse(c, http.StatusConflict, err.Error())
		return
	}
	if errors.Is(err, models.ErrOrganizationUnavailable) {
		utils.ErrorResponse(c, http.StatusConflict, err.Error())
		return
	}
	if errors.Is(err, pgx.ErrNoRows) {
		utils.ErrorResponse(c, http.StatusNotFound, "Prior request not found")
		return
	}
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
	if writeRequestPage(c, "user", id) {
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
	if writeRequestPage(c, "institution", org) {
		return
	}
	requests, err := models.GetConsentRequestsByRequester(org, "organization")
	writeRequests(c, requests, err)
}

func writeRequestPage(c *gin.Context, scope, id string) bool {
	limit, offset, paged, valid := pageParams(c)
	if !valid {
		return true
	}
	status, search := c.Query("status"), strings.TrimSpace(c.Query("search"))
	if !paged && status == "" && search == "" {
		return false
	}
	if (status != "" && !slices.Contains([]string{"pending", "approved", "rejected", "expired"}, status)) || len(search) > 150 {
		utils.ErrorResponse(c, http.StatusBadRequest, "Invalid request filter")
		return true
	}
	requests, counts, err := models.ConsentRequestPage(c.Request.Context(), scope, id, status, search, limit+1, offset)
	if err != nil {
		utils.ErrorResponse(c, http.StatusServiceUnavailable, "Could not load requests")
		return true
	}
	if len(requests) > limit {
		requests = requests[:limit]
		utils.SuccessResponse(c, gin.H{"requests": requests, "count": len(requests), "counts": counts, "more": true, "limit": limit, "offset": offset})
	} else {
		utils.SuccessResponse(c, gin.H{"requests": requests, "count": len(requests), "counts": counts, "more": false, "limit": limit, "offset": offset})
	}
	return true
}

func GetConsentRequest(c *gin.Context) {
	req := accessibleRequest(c)
	if req != nil {
		utils.SuccessResponse(c, req)
	}
}

func ConsentTimeline(c *gin.Context) {
	req := accessibleRequest(c)
	if req == nil {
		return
	}
	events, err := models.RequestTimeline(c.Request.Context(), req.ID)
	if err != nil {
		utils.ErrorResponse(c, http.StatusServiceUnavailable, "Could not load the consent timeline")
		return
	}
	utils.SuccessResponse(c, events)
}

func accessibleRequest(c *gin.Context) *models.ConsentRequest {
	if _, err := uuid.Parse(c.Param("id")); err != nil {
		utils.ErrorResponse(c, http.StatusNotFound, "Request not found")
		return nil
	}
	req, err := models.GetConsentRequestByID(c.Request.Context(), c.Param("id"))
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		utils.ErrorResponse(c, http.StatusServiceUnavailable, "Could not load the consent request")
		return nil
	}
	if errors.Is(err, pgx.ErrNoRows) || (req.UserID != c.GetString("user_id") && !(req.RequesterType == "organization" &&
		req.RequesterID == c.GetString("organization_id") && c.GetString("user_type") == "institution_admin")) {
		utils.ErrorResponse(c, http.StatusNotFound, "Request not found")
		return nil
	}
	return req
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
	req, err := models.RespondToAuditedConsentRequest(c.Request.Context(), c.Param("id"), body.Message, approve, body.Fields, actorFor(c))
	switch {
	case errors.Is(err, pgx.ErrNoRows):
		utils.ErrorResponse(c, http.StatusNotFound, "Request not found")
	case errors.Is(err, models.ErrRequestUnavailable), errors.Is(err, models.ErrOrganizationUnavailable):
		utils.ErrorResponse(c, http.StatusConflict, err.Error())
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
