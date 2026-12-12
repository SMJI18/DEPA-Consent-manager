package middlewares

import (
	"log/slog"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

func RequestLog() gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		requestID := uuid.NewString()
		c.Set("request_id", requestID)
		c.Header("X-Request-ID", requestID)
		c.Next()
		route := c.FullPath()
		if route == "/health" || route == "/health/live" || route == "/health/ready" {
			return
		}
		requestLog := slog.Info
		if c.Writer.Status() >= 500 {
			requestLog = slog.Error
		}
		requestLog("http request", "request_id", requestID, "method", c.Request.Method,
			"route", route, "status", c.Writer.Status(), "duration_ms", time.Since(start).Milliseconds())
	}
}
