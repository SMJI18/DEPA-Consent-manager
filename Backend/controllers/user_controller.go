package controllers

import (
	"depa-consent-backend/models"
	"depa-consent-backend/services"
	"depa-consent-backend/utils"
	"errors"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

func GetCurrentUser(c *gin.Context) {
	user := *c.MustGet("user").(*models.User)
	user.UserType = user.Role()
	utils.SuccessResponse(c, user)
}

func GetUser(c *gin.Context) {
	if c.Param("id") != c.GetString("user_id") {
		utils.ErrorResponse(c, http.StatusForbidden, "You can only view your own profile")
		return
	}
	GetCurrentUser(c)
}

func CreateUser(c *gin.Context) {
	var body struct {
		Email    string `json:"email" binding:"required,email"`
		Name     string `json:"full_name" binding:"required,max=120"`
		Password string `json:"password" binding:"required,min=12"`
	}
	if err := c.ShouldBindJSON(&body); err != nil || len(body.Password) > 72 || strings.TrimSpace(body.Name) == "" {
		utils.ErrorResponse(c, http.StatusBadRequest, "Enter a name, valid email, and password of 12 to 72 bytes")
		return
	}
	hash, err := utils.HashPassword(body.Password)
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, "Could not secure the password")
		return
	}
	user, err := models.CreateUser(models.User{Email: body.Email, FullName: strings.TrimSpace(body.Name),
		PasswordHash: hash, UserType: "end_user", Status: "active"})
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" {
		utils.ErrorResponse(c, http.StatusConflict, "An account already uses that email")
		return
	}
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, "Could not create the account")
		return
	}
	utils.SuccessResponse(c, user)
}

func GetUserConsents(c *gin.Context) {
	if c.Param("id") != c.GetString("user_id") {
		utils.ErrorResponse(c, http.StatusForbidden, "You can only view your own consent")
		return
	}
	consents, err := models.GetConsentsByUserID(c.Param("id"))
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, "Could not load consents")
		return
	}
	utils.SuccessResponse(c, consents)
}

func GetMyGrants(c *gin.Context) {
	grants, err := models.GetConsentArtifactsByUser(c.GetString("user_id"))
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, "Could not load access grants")
		return
	}
	utils.SuccessResponse(c, grants)
}

func RevokeMyGrant(c *gin.Context) {
	id := c.Param("id")
	if _, err := uuid.Parse(id); err != nil {
		utils.ErrorResponse(c, http.StatusNotFound, "Grant not found")
		return
	}
	userID := c.GetString("user_id")
	err := models.RevokeConsentArtifact(id, userID)
	if errors.Is(err, pgx.ErrNoRows) {
		utils.ErrorResponse(c, http.StatusNotFound, "Grant not found")
		return
	}
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, "Could not revoke access")
		return
	}
	services.PublishConsentRevoked(userID, id, map[string]interface{}{"artifact_id": id})
	utils.SuccessResponse(c, gin.H{"status": "revoked"})
}
