package middlewares

import (
	"depa-consent-backend/models"
	"depa-consent-backend/utils"
	"net/http"
	"os"
	"strings"

	"github.com/gin-gonic/gin"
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
		id, _, err := utils.ValidateJWT(bearerToken(c), os.Getenv("JWT_SECRET"))
		if err != nil || id == "" {
			utils.ErrorResponse(c, http.StatusUnauthorized, "Sign in to continue")
			c.Abort()
			return
		}
		user, err := models.GetUserByID(id)
		if err != nil || user.Status != "active" {
			utils.ErrorResponse(c, http.StatusUnauthorized, "Account is unavailable")
			c.Abort()
			return
		}
		c.Set("user_id", user.ID)
		c.Set("user_type", user.Role())
		c.Set("organization_id", user.OrganizationID)
		c.Set("user", user)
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
