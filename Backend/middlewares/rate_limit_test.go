package middlewares

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestAuthenticationRateLimitsByAddress(t *testing.T) {
	router := gin.New()
	if err := router.SetTrustedProxies(nil); err != nil {
		t.Fatal(err)
	}
	router.POST("/login", RateLimitMiddleware(1), func(c *gin.Context) { c.Status(http.StatusNoContent) })

	for _, test := range []struct {
		address string
		status  int
	}{
		{"192.0.2.1:1234", http.StatusNoContent},
		{"192.0.2.1:1235", http.StatusTooManyRequests},
		{"192.0.2.2:1234", http.StatusNoContent},
	} {
		request := httptest.NewRequest(http.MethodPost, "/login", nil)
		request.RemoteAddr = test.address
		recorder := httptest.NewRecorder()
		router.ServeHTTP(recorder, request)
		if recorder.Code != test.status {
			t.Fatalf("got %d for %s, want %d", recorder.Code, test.address, test.status)
		}
		if test.status == http.StatusTooManyRequests && recorder.Header().Get("Retry-After") == "" {
			t.Fatal("rate limit response omitted retry time")
		}
	}
}
func TestIPRateLimitIgnoresUntrustedForwardingHeaders(t *testing.T) {
	router := gin.New()
	router.RemoteIPHeaders = []string{"X-Forwarded-For"}
	if err := router.SetTrustedProxies([]string{"192.0.2.100/32"}); err != nil {
		t.Fatal(err)
	}
	router.GET("/", RateLimitMiddleware(1), func(c *gin.Context) { c.Status(http.StatusNoContent) })
	actual := func(remote, forwarded string) int {
		req := httptest.NewRequest(http.MethodGet, "/", nil)
		req.RemoteAddr = remote + ":4000"
		req.Header.Set("X-Forwarded-For", forwarded)
		res := httptest.NewRecorder()
		router.ServeHTTP(res, req)
		return res.Code
	}
	if actual("192.0.2.200", "198.51.100.1") != http.StatusNoContent || actual("192.0.2.200", "198.51.100.2") != http.StatusTooManyRequests {
		t.Fatal("an untrusted direct connection was able to vary its apparent address")
	}
	if actual("192.0.2.100", "198.51.100.1") != http.StatusNoContent || actual("192.0.2.100", "198.51.100.2") != http.StatusNoContent {
		t.Fatal("two distinct addresses on a trusted proxy shared the same limit")
	}
}
