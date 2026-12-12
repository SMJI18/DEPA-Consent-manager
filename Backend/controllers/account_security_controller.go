package controllers

import (
	"crypto/sha256"
	"depa-consent-backend/models"
	"depa-consent-backend/services"
	"depa-consent-backend/utils"
	"errors"
	"log/slog"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

var (
	loginAccountLimit    = credentialLimit(12)
	clientAccountLimit   = credentialLimit(30)
	confirmAccountLimit  = credentialLimit(10)
	recoveryAccountLimit = credentialLimit(8)
)

func credentialLimit(limit int) func(*gin.Context, string) bool {
	var mu sync.Mutex
	resetAt := time.Now().Add(time.Minute)
	used := map[[32]byte]int{}
	return func(c *gin.Context, identity string) bool {
		key := sha256.Sum256([]byte(strings.ToLower(strings.TrimSpace(identity))))
		mu.Lock()
		if time.Now().After(resetAt) {
			clear(used)
			resetAt = time.Now().Add(time.Minute)
		}
		allowed := used[key] < limit
		if allowed {
			used[key]++
		}
		mu.Unlock()
		if !allowed {
			c.Header("Retry-After", "60")
			utils.ErrorResponse(c, http.StatusTooManyRequests, "Too many attempts. Try again in a minute.")
		}
		return allowed
	}
}

func logAccountMailFailure() {
	slog.Warn("account email could not be queued")
}

func RequestPasswordReset(c *gin.Context) {
	var input struct {
		Email string `json:"email" binding:"required,email,max=254"`
	}
	if c.ShouldBindJSON(&input) != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "Enter a valid email")
		return
	}
	if !recoveryAccountLimit(c, input.Email) {
		return
	}
	if err := models.QueueAccountMail(c.Request.Context(), input.Email, models.PasswordRecovery, services.AccountMailKey()); err != nil {
		logAccountMailFailure()
	}
	c.JSON(http.StatusAccepted, gin.H{"success": true})
}

func ResetPassword(c *gin.Context) {
	var input struct {
		Email    string `json:"email" binding:"required,email,max=254"`
		Code     string `json:"code" binding:"required,len=43"`
		Password string `json:"new_password" binding:"required,min=12,max=72"`
	}
	if c.ShouldBindJSON(&input) != nil || len(input.Password) > 72 {
		utils.ErrorResponse(c, http.StatusBadRequest, "Enter your email, reset code, and a password of 12 to 72 bytes")
		return
	}
	if !confirmAccountLimit(c, input.Email) {
		return
	}
	savePassword(c, input.Email, input.Code, "", input.Password)
}

func ChangePassword(c *gin.Context) {
	var input struct {
		Current  string `json:"current_password" binding:"required,max=72"`
		Password string `json:"new_password" binding:"required,min=12,max=72"`
	}
	if c.ShouldBindJSON(&input) != nil || len(input.Password) > 72 || input.Password == input.Current {
		utils.ErrorResponse(c, http.StatusBadRequest, "Choose a different password of 12 to 72 bytes")
		return
	}
	user := c.MustGet("user").(*models.User)
	if !confirmAccountLimit(c, user.Email) {
		return
	}
	if !utils.CheckPasswordHash(input.Current, user.PasswordHash) {
		utils.ErrorResponse(c, http.StatusBadRequest, "Current password is incorrect")
		return
	}
	savePassword(c, "", "", user.PasswordHash, input.Password)
}

func savePassword(c *gin.Context, email, code, oldHash, password string) {
	hash, err := utils.HashPassword(password)
	if err == nil {
		err = models.UpdateAccountPassword(c.Request.Context(), actorFor(c), email, code, oldHash, hash)
	}
	switch {
	case errors.Is(err, models.ErrCredentialChanged):
		utils.ErrorResponse(c, http.StatusBadRequest, "The code or current password is invalid or expired")
	case err != nil:
		utils.ErrorResponse(c, http.StatusServiceUnavailable, "Could not update the password")
	default:
		c.Status(http.StatusNoContent)
	}
}

func GetAccountSecurity(c *gin.Context) {
	sessions, err := models.AccountSessions(c.Request.Context(), c.GetString("user_id"), c.GetString("session_token"))
	if err != nil {
		utils.ErrorResponse(c, http.StatusServiceUnavailable, "Could not load sessions")
		return
	}
	events, err := models.AccountSecurityActivity(c.Request.Context(), c.GetString("user_id"))
	if err != nil {
		utils.ErrorResponse(c, http.StatusServiceUnavailable, "Could not load security activity")
		return
	}
	utils.SuccessResponse(c, gin.H{"sessions": sessions, "activity": events})
}

func EndAccountSession(all bool) gin.HandlerFunc {
	return func(c *gin.Context) {
		id := c.Param("id")
		if !all && uuid.Validate(id) != nil {
			utils.ErrorResponse(c, http.StatusNotFound, "Session not found")
			return
		}
		err := models.EndAccountSessions(c.Request.Context(), actorFor(c), id, c.GetString("session_token"), all)
		switch {
		case errors.Is(err, pgx.ErrNoRows) && !all:
			utils.ErrorResponse(c, http.StatusNotFound, "Session not found")
		case err != nil && !errors.Is(err, pgx.ErrNoRows):
			utils.ErrorResponse(c, http.StatusServiceUnavailable, "Could not end sessions")
		default:
			c.Status(http.StatusNoContent)
		}
	}
}
