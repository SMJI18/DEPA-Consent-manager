package middlewares

import (
	"depa-consent-backend/models"
	"depa-consent-backend/utils"
	"net/http"
	"strconv"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
)

func RateLimitMiddleware(limit int) gin.HandlerFunc {
	return rateLimit(time.Minute, func(c *gin.Context) (string, int) { return c.ClientIP(), limit })
}

func LimitClientVerification() gin.HandlerFunc {
	return rateLimit(time.Hour, func(c *gin.Context) (string, int) {
		client := c.MustGet("client").(*models.Client)
		return client.ID, max(1, client.RateLimitPerHour)
	})
}

func rateLimit(interval time.Duration, identity func(*gin.Context) (string, int)) gin.HandlerFunc {
	var mutex sync.Mutex
	window := time.Now()
	counts := make(map[string]int)
	return func(c *gin.Context) {
		key, limit := identity(c)
		mutex.Lock()
		if time.Since(window) >= interval {
			clear(counts)
			window = time.Now()
		}
		retryAfter := max(1, int(time.Until(window.Add(interval)).Seconds())+1)
		limited := counts[key] >= limit
		if !limited {
			counts[key]++
		}
		mutex.Unlock()
		if limited {
			c.Header("Retry-After", strconv.Itoa(retryAfter))
			utils.ErrorResponse(c, http.StatusTooManyRequests, "Too many requests")
			c.Abort()
		}
	}
}
