package middlewares

import (
	"depa-consent-backend/models"
	"depa-consent-backend/utils"
	"errors"
	"net/http"
	"os"
	"slices"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5"
)

func ClientAuthMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		id, version, err := utils.ValidateClientJWT(bearerToken(c), os.Getenv("JWT_SECRET"))
		if err != nil || id == "" {
			utils.ErrorResponse(c, http.StatusUnauthorized, "A client token is required")
			c.Abort()
			return
		}
		client, err := models.GetClientByID(c.Request.Context(), id)
		if err != nil && !errors.Is(err, pgx.ErrNoRows) {
			utils.ErrorResponse(c, http.StatusServiceUnavailable, "Client verification is temporarily unavailable")
			c.Abort()
			return
		}
		if err != nil || client.Status != "active" || client.SecretVersion != version {
			utils.ErrorResponse(c, http.StatusUnauthorized, "Client is unavailable")
			c.Abort()
			return
		}
		if !slices.Contains(client.AllowedScopes, "verify_consent") {
			utils.ErrorResponse(c, http.StatusForbidden, "Client lacks the verify_consent scope")
			c.Abort()
			return
		}
		c.Set("client_id", client.ClientID)
		c.Set("client", client)
		c.Set("organization_id", client.OrganizationID)
		c.Next()
	}
}
