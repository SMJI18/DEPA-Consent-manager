package controllers

import (
	"depa-consent-backend/models"
	"depa-consent-backend/utils"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
)

func Login(c *gin.Context) {
	var req struct {
		Email    string `json:"email" binding:"required"`
		Password string `json:"password" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "Invalid request")
		return
	}
	user, err := models.GetUserByEmail(strings.TrimSpace(req.Email))
	if err != nil || !utils.CheckPasswordHash(req.Password, user.PasswordHash) {
		utils.ErrorResponse(c, http.StatusUnauthorized, "Invalid credentials")
		return
	}
	if user.Status != "active" {
		utils.ErrorResponse(c, http.StatusForbidden, "Account pending approval")
		return
	}
	switch user.Role() {
	case "end_user", "institution_admin", "system_admin":
	default:
		utils.ErrorResponse(c, http.StatusForbidden, "Account role is unavailable")
		return
	}
	token, err := utils.GenerateJWT(user.ID, user.Role(), os.Getenv("JWT_SECRET"), 24*time.Hour)
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, "Token error")
		return
	}
	c.Set("user_id", user.ID)
	c.Header("Cache-Control", "no-store")
	user.UserType = user.Role()
	utils.SuccessResponse(c, gin.H{"token": token, "user": user})
}

func ClientToken(c *gin.Context) {
	var req struct {
		ClientID     string `json:"client_id" binding:"required"`
		ClientSecret string `json:"client_secret" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "Invalid request")
		return
	}
	client, err := models.GetClientByID(req.ClientID)
	if err != nil || client.Status != "active" || !utils.CheckPasswordHash(req.ClientSecret, client.ClientSecretHash) {
		utils.ErrorResponse(c, http.StatusUnauthorized, "Invalid credentials")
		return
	}
	token, err := utils.GenerateClientJWT(client.ClientID, os.Getenv("JWT_SECRET"), client.SecretVersion, time.Hour)
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, "Token error")
		return
	}
	c.Header("Cache-Control", "no-store")
	utils.SuccessResponse(c, gin.H{"access_token": token, "token_type": "bearer"})
}
