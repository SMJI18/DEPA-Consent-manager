package middlewares

import (
	"depa-consent-backend/utils"
	"encoding/base64"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
)

func TestAuthenticationDistinguishesOutageFromInvalidCredentials(t *testing.T) {
	// This test leaves the database uninitialized so lookups fail as an
	// infrastructure error rather than returning a missing credential.
	signingKey := "synthetic authentication test signing key"
	t.Setenv("JWT_SECRET", signingKey)
	clientToken, err := utils.GenerateClientJWT("fixture-client", signingKey, 1, time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	router := gin.New()
	handler := func(c *gin.Context) { c.Status(http.StatusNoContent) }
	router.GET("/user", AuthMiddleware(), handler)
	router.GET("/client", ClientAuthMiddleware(), handler)
	session := base64.RawURLEncoding.EncodeToString(make([]byte, 32))

	for _, test := range []struct {
		name, path, token string
		status            int
	}{
		{"missing session", "/user", "", http.StatusUnauthorized},
		{"malformed session", "/user", "not-a-session-token", http.StatusUnauthorized},
		{"session lookup unavailable", "/user", session, http.StatusServiceUnavailable},
		{"malformed client token", "/client", "not-a-client-token", http.StatusUnauthorized},
		{"client lookup unavailable", "/client", clientToken, http.StatusServiceUnavailable},
	} {
		t.Run(test.name, func(t *testing.T) {
			request := httptest.NewRequest(http.MethodGet, test.path, nil)
			if test.token != "" {
				request.Header.Set("Authorization", "Bearer "+test.token)
			}
			response := httptest.NewRecorder()
			router.ServeHTTP(response, request)
			if response.Code != test.status {
				t.Fatalf("received %d, want %d", response.Code, test.status)
			}
		})
	}
}
