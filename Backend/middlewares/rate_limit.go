package middlewares

import (
	"depa-consent-backend/utils"
	"net/http"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
)

func RateLimitMiddleware(limit int) gin.HandlerFunc {
	var mutex sync.Mutex
	window := time.Now()
	counts := make(map[string]int)
	return func(c *gin.Context) {
		key := c.ClientIP()
		mutex.Lock()
		if time.Since(window) >= time.Minute {
			clear(counts)
			window = time.Now()
		}
		limited := counts[key] >= limit
		if !limited {
			counts[key]++
		}
		mutex.Unlock()
		if limited {
			c.Header("Retry-After", "60")
			utils.ErrorResponse(c, http.StatusTooManyRequests, "Too many requests")
			c.Abort()
		}
	}
}
