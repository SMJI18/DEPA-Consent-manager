package utils

import (
	"crypto/rand"
	"encoding/hex"
	"github.com/gin-gonic/gin"
)

func SuccessResponse(c *gin.Context, data interface{}) {
	c.JSON(200, gin.H{"success": true, "data": data})
}

func ErrorResponse(c *gin.Context, code int, message string) {
	if code == 500 {
		message = "An internal error prevented the operation"
	}
	errorCode := map[int]string{400: "invalid_input", 401: "authentication_required", 403: "permission_denied",
		404: "not_found", 409: "conflict", 429: "rate_limited", 500: "internal_error", 503: "unavailable"}[code]
	if errorCode == "" {
		errorCode = "request_failed"
	}
	c.JSON(code, gin.H{"success": false, "error": message, "code": errorCode, "request_id": c.GetString("request_id")})
}

func GenerateID() string {
	bytes := make([]byte, 8)
	rand.Read(bytes)
	return hex.EncodeToString(bytes)
}
