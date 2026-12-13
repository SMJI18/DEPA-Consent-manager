package controllers

import (
	"depa-consent-backend/models"
	"depa-consent-backend/utils"
	"errors"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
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
		Email    string `json:"email" binding:"required,email,max=254"`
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
	user, err := models.CreateAuditedUser(c.Request.Context(), models.User{Email: body.Email, FullName: strings.TrimSpace(body.Name),
		PasswordHash: hash, UserType: "end_user", Status: "active"}, models.AuditActor{Kind: "user", Role: "end_user", RequestID: c.GetString("request_id")})
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" {
		c.JSON(http.StatusAccepted, gin.H{"success": true})
		return
	}
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, "Could not create the account")
		return
	}
	sendVerification(c, user)
	c.JSON(http.StatusAccepted, gin.H{"success": true})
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
	limit, offset, paged, valid := pageParams(c)
	if !valid {
		return
	}
	if paged {
		grants, err := models.ConsentArtifactsPage(c.Request.Context(), c.GetString("user_id"), limit+1, offset)
		if err != nil {
			utils.ErrorResponse(c, http.StatusServiceUnavailable, "Could not load access grants")
			return
		}
		active, err := models.CountActiveGrants(c.Request.Context(), c.GetString("user_id"))
		if err != nil {
			utils.ErrorResponse(c, http.StatusServiceUnavailable, "Could not load grant totals")
			return
		}
		utils.SuccessResponse(c, gin.H{"items": grants[:min(len(grants), limit)], "active": active, "more": len(grants) > limit, "offset": offset, "limit": limit})
		return
	}
	grants, err := models.GetConsentArtifactsByUser(c.GetString("user_id"))
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, "Could not load access grants")
		return
	}
	utils.SuccessResponse(c, grants)
}
