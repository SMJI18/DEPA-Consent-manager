package controllers

import (
	"depa-consent-backend/models"
	"depa-consent-backend/utils"
	"errors"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
)

func OrganizationSignup(c *gin.Context) {
	var req struct {
		OrganizationName string `json:"organization_name" binding:"required"`
		ContactEmail     string `json:"contact_email" binding:"required,email"`
		ContactPhone     string `json:"contact_phone"`
		AdminName        string `json:"admin_name" binding:"required"`
		AdminEmail       string `json:"admin_email" binding:"required,email"`
		AdminPhone       string `json:"admin_phone"`
		Password         string `json:"password" binding:"required,min=12"`
		Notes            string `json:"notes" binding:"max=1000"`
	}
	if err := c.ShouldBindJSON(&req); err != nil || len(req.Password) > 72 || strings.TrimSpace(req.OrganizationName) == "" || strings.TrimSpace(req.AdminName) == "" {
		utils.ErrorResponse(c, http.StatusBadRequest, "Enter valid names, emails, and a password of 12 to 72 bytes")
		return
	}

	hash, err := utils.HashPassword(req.Password)
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, "Failed to secure password")
		return
	}

	_, admin, err := models.CreateOrganizationSignup(models.OrganizationSignupInput{
		Name:              req.OrganizationName,
		ContactEmail:      req.ContactEmail,
		ContactPhone:      req.ContactPhone,
		AdminFullName:     req.AdminName,
		AdminEmail:        strings.ToLower(req.AdminEmail),
		AdminPhone:        req.AdminPhone,
		AdminPasswordHash: hash,
	})

	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" {
		c.JSON(http.StatusAccepted, gin.H{"success": true})
		return
	}
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, "Could not submit the application")
		return
	}

	sendVerification(c, admin)
	c.JSON(http.StatusAccepted, gin.H{"success": true})
}

func ListOrganizationsByStatus(c *gin.Context) {
	status := c.DefaultQuery("status", "pending")
	if status != "pending" && status != "approved" && status != "rejected" && status != "suspended" {
		utils.ErrorResponse(c, http.StatusBadRequest, "Invalid organization status")
		return
	}
	limit, offset, paged, valid := pageParams(c)
	if !valid {
		return
	}
	if paged {
		page, err := models.OrganizationPage(c.Request.Context(), status, limit+1, offset)
		if err != nil {
			utils.ErrorResponse(c, http.StatusServiceUnavailable, "Could not list organizations")
			return
		}
		writePage(c, page, limit, offset)
		return
	}
	orgs, err := models.GetOrganizationsByStatus(status)
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, "Could not list organizations")
		return
	}
	utils.SuccessResponse(c, orgs)
}

func OrganizationAvailability(suspended bool) gin.HandlerFunc {
	return func(c *gin.Context) {
		id := c.Param("id")
		if uuid.Validate(id) != nil {
			utils.ErrorResponse(c, http.StatusNotFound, "Organization not found")
			return
		}
		org, err := models.SetOrganizationAvailability(c.Request.Context(), id, suspended, actorFor(c))
		switch {
		case errors.Is(err, pgx.ErrNoRows):
			utils.ErrorResponse(c, http.StatusConflict, "Institution state has already changed")
		case err != nil:
			utils.ErrorResponse(c, http.StatusServiceUnavailable, "Could not change institution availability")
		default:
			utils.SuccessResponse(c, org)
		}
	}
}

func ApproveOrganization(c *gin.Context) {
	updateOrganizationStatus(c, "approved")
}

func RejectOrganization(c *gin.Context) {
	updateOrganizationStatus(c, "rejected")
}

func updateOrganizationStatus(c *gin.Context, status string) {
	id := c.Param("id")
	if _, err := uuid.Parse(id); err != nil {
		utils.ErrorResponse(c, http.StatusNotFound, "Organization not found")
		return
	}
	var body struct {
		Note string `json:"note" binding:"max=1000"`
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "Invalid review note")
		return
	}
	org, err := models.ReviewOrganization(c.Request.Context(), id, status, body.Note, actorFor(c))
	if errors.Is(err, pgx.ErrNoRows) {
		utils.ErrorResponse(c, http.StatusConflict, "Organization is no longer pending")
		return
	}
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, "Could not update the organization")
		return
	}
	utils.SuccessResponse(c, org)
}
