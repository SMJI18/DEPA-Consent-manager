package middlewares

import (
	"depa-consent-backend/models"
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
)

func AuditLogger() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Next()
		if c.Request.Method == http.MethodOptions || c.Request.URL.Path == "/health" {
			return
		}
		actor := "anonymous"
		if id := c.GetString("user_id"); id != "" {
			actor = "user:" + id
		} else if id := c.GetString("client_id"); id != "" {
			actor = "client:" + id
		}
		path := c.FullPath()
		if path == "" {
			path = "unmatched"
		}
		if _, err := models.CreateAuditLog(actor, c.Request.Method+" "+path, nil, nil, map[string]interface{}{
			"status_code": c.Writer.Status(),
		}); err != nil {
			log.Printf("Failed to persist request audit: %v", err)
		}
	}
}
