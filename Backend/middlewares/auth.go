package middlewares

import (
	"depa-consent-backend/models"
	"depa-consent-backend/utils"
	"errors"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5"
)

func bearerToken(c *gin.Context) string {
	parts := strings.Fields(c.GetHeader("Authorization"))
	if len(parts) == 2 && strings.EqualFold(parts[0], "Bearer") {
		return parts[1]
	}
	return ""
}

func AuthMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		token := bearerToken(c)
		if token == "" {
			utils.ErrorResponse(c, http.StatusUnauthorized, "Sign in to continue")
			c.Abort()
			return
		}
		user, err := models.SessionUser(c.Request.Context(), token)
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				utils.ErrorResponse(c, http.StatusUnauthorized, "Sign in to continue")
			} else {
				utils.ErrorResponse(c, http.StatusServiceUnavailable, "Session verification is temporarily unavailable")
			}
			c.Abort()
			return
		}
		c.Set("user_id", user.ID)
		c.Set("user_type", user.Role())
		c.Set("organization_id", user.OrganizationID)
		c.Set("user", user)
		c.Set("session_token", token)
		c.Next()
	}
}

func RequireRole(role string) gin.HandlerFunc {
	return func(c *gin.Context) {
		if c.GetString("user_type") != role {
			utils.ErrorResponse(c, http.StatusForbidden, "You do not have access to this operation")
			c.Abort()
		}
	}
}
