package controllers

import (
	"depa-consent-backend/models"
	"depa-consent-backend/services"
	"depa-consent-backend/utils"
	"errors"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5"
)

var invalidLoginHash, _ = utils.HashPassword("invalid synthetic login credential")

func Login(c *gin.Context) {
	var req struct {
		Email    string `json:"email" binding:"required,max=254"`
		Password string `json:"password" binding:"required,max=72"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "Invalid request")
		return
	}
	if !loginAccountLimit(c, req.Email) {
		return
	}
	user, err := models.GetUserByEmail(c.Request.Context(), strings.TrimSpace(req.Email))
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		utils.ErrorResponse(c, http.StatusServiceUnavailable, "Sign-in is temporarily unavailable")
		return
	}
	passwordHash := invalidLoginHash
	if err == nil {
		passwordHash = user.PasswordHash
	}
	if !utils.CheckPasswordHash(req.Password, passwordHash) || err != nil {
		utils.ErrorResponse(c, http.StatusUnauthorized, "Invalid credentials")
		return
	}
	allowed, err := models.AccountCanSignIn(c.Request.Context(), user.ID)
	if err != nil {
		utils.ErrorResponse(c, http.StatusServiceUnavailable, "Sign-in is temporarily unavailable")
		return
	}
	if !allowed {
		utils.ErrorResponse(c, http.StatusUnauthorized, "Unable to sign in. Verify your email and contact your administrator if needed.")
		return
	}
	c.Set("user_id", user.ID)
	c.Set("user_type", user.Role())
	c.Set("organization_id", user.OrganizationID)
	token, err := models.StartAuditedSession(c.Request.Context(), actorFor(c), user.PasswordHash)
	if errors.Is(err, models.ErrCredentialChanged) {
		utils.ErrorResponse(c, http.StatusUnauthorized, "Invalid credentials")
		return
	}
	if err != nil {
		utils.ErrorResponse(c, http.StatusServiceUnavailable, "Could not start a session")
		return
	}
	c.Set("user_id", user.ID)
	c.Header("Cache-Control", "no-store")
	user.UserType = user.Role()
	utils.SuccessResponse(c, gin.H{"token": token, "user": user})
}

func ClientToken(c *gin.Context) {
	var req struct {
		ClientID     string `json:"client_id" binding:"required,max=128"`
		ClientSecret string `json:"client_secret" binding:"required,max=72"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "Invalid request")
		return
	}
	if !clientAccountLimit(c, req.ClientID) {
		return
	}
	client, err := models.GetClientByID(c.Request.Context(), req.ClientID)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		utils.ErrorResponse(c, http.StatusServiceUnavailable, "Client authentication is temporarily unavailable")
		return
	}
	hash := invalidLoginHash
	if err == nil {
		hash = client.ClientSecretHash
	}
	if !utils.CheckPasswordHash(req.ClientSecret, hash) || err != nil || client.Status != "active" {
		utils.ErrorResponse(c, http.StatusUnauthorized, "Invalid credentials")
		return
	}
	approved, err := models.ClientOrganizationIsActive(c.Request.Context(), client.OrganizationID)
	if err != nil {
		utils.ErrorResponse(c, http.StatusServiceUnavailable, "Client authentication is temporarily unavailable")
		return
	}
	if !approved {
		utils.ErrorResponse(c, http.StatusUnauthorized, "Invalid credentials")
		return
	}
	token, err := utils.GenerateClientJWT(client.ClientID, os.Getenv("JWT_SECRET"), client.SecretVersion, 10*time.Minute)
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, "Token error")
		return
	}
	c.Header("Cache-Control", "no-store")
	utils.SuccessResponse(c, gin.H{"access_token": token, "token_type": "bearer", "expires_in": 600})
}

func Logout(c *gin.Context) {
	if err := models.EndAccountSessions(c.Request.Context(), actorFor(c), "", c.GetString("session_token"), false); err != nil && !errors.Is(err, pgx.ErrNoRows) {
		utils.ErrorResponse(c, http.StatusServiceUnavailable, "Could not end the session")
		return
	}
	c.Status(http.StatusNoContent)
}

func RequestEmailVerification(c *gin.Context) {
	var request struct {
		Email string `json:"email" binding:"required,email,max=254"`
	}
	if err := c.ShouldBindJSON(&request); err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "Enter a valid email")
		return
	}
	if err := models.QueueAccountMail(c.Request.Context(), request.Email, models.EmailVerification, services.AccountMailKey()); err != nil {
		utils.ErrorResponse(c, http.StatusServiceUnavailable, "Email requests are temporarily unavailable")
		return
	}
	c.JSON(http.StatusAccepted, gin.H{"success": true})
}

func VerifyEmail(c *gin.Context) {
	var request struct {
		Code     string `json:"code" binding:"required,len=43"`
		Email    string `json:"email" binding:"required,email,max=254"`
		Password string `json:"password" binding:"required,max=72"`
	}
	if err := c.ShouldBindJSON(&request); err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "Enter the verification code")
		return
	}
	if !confirmAccountLimit(c, request.Email) {
		return
	}
	user, lookupErr := models.GetUserByEmail(c.Request.Context(), request.Email)
	if lookupErr != nil && !errors.Is(lookupErr, pgx.ErrNoRows) {
		utils.ErrorResponse(c, http.StatusServiceUnavailable, "Email verification is temporarily unavailable")
		return
	}
	hash := invalidLoginHash
	if lookupErr == nil {
		hash = user.PasswordHash
	}
	if !utils.CheckPasswordHash(request.Password, hash) || lookupErr != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "The account details or code are invalid")
		return
	}
	valid, err := models.ConfirmAccountEmail(c.Request.Context(), models.AuditActor{ID: user.ID, Kind: "user",
		Role: user.Role(), OrganizationID: user.OrganizationID, RequestID: c.GetString("request_id")}, request.Code, hash)
	if err != nil {
		utils.ErrorResponse(c, http.StatusServiceUnavailable, "Could not verify email")
		return
	}
	if !valid {
		utils.ErrorResponse(c, http.StatusBadRequest, "The code is invalid or expired")
		return
	}
	c.Status(http.StatusNoContent)
}

func sendVerification(c *gin.Context, user *models.User) {
	if err := models.QueueAccountMail(c.Request.Context(), user.Email, models.EmailVerification, services.AccountMailKey()); err != nil {
		logAccountMailFailure()
	}
}
