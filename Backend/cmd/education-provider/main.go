// The reference provider serves a synthetic education record from its own process.
package main

import (
	"bytes"
	"context"
	"crypto/subtle"
	"encoding/json"
	"errors"
	"io"
	"log"
	"net/http"
	"net/url"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/google/uuid"
)

type provider struct {
	client       *http.Client
	baseURL      string
	clientID     string
	clientSecret string
	providerKey  string
	principal    string
	mu           sync.Mutex
	token        string
	tokenExpiry  time.Time
}

type verification struct {
	Principal string `json:"user_id"`
	Field     string `json:"asset_key"`
	Purpose   string `json:"purpose"`
	Operation string `json:"action"`
	GrantID   string `json:"grant_id,omitempty"`
}

var errClientAuth = errors.New("consent service rejected client authentication")

func (p *provider) post(ctx context.Context, path string, body any, token string, response any) error {
	raw, err := json.Marshal(body)
	if err != nil {
		return err
	}
	request, err := http.NewRequestWithContext(ctx, http.MethodPost, p.baseURL+path, bytes.NewReader(raw))
	if err != nil {
		return err
	}
	request.Header.Set("Content-Type", "application/json")
	if token != "" {
		request.Header.Set("Authorization", "Bearer "+token)
	}
	result, err := p.client.Do(request)
	if err != nil {
		return err
	}
	defer result.Body.Close()
	if result.StatusCode == http.StatusUnauthorized {
		return errClientAuth
	}
	if result.StatusCode != http.StatusOK {
		return errors.New("consent service did not return a decision")
	}
	const maxResponseBytes = 16 << 10
	payload, err := io.ReadAll(io.LimitReader(result.Body, maxResponseBytes+1))
	if err != nil {
		return err
	}
	if len(payload) > maxResponseBytes {
		return errors.New("consent service response exceeded the size limit")
	}
	return json.Unmarshal(payload, response)
}

func write(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

func (p *provider) clientToken(ctx context.Context, rejected string) (string, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.token != "" && p.token != rejected && time.Now().Before(p.tokenExpiry) {
		return p.token, nil
	}
	p.token = ""
	var credentials struct {
		Success bool `json:"success"`
		Data    struct {
			AccessToken string `json:"access_token"`
			ExpiresIn   int    `json:"expires_in"`
			TokenType   string `json:"token_type"`
		} `json:"data"`
	}
	if err := p.post(ctx, "/auth/token", map[string]string{"client_id": p.clientID, "client_secret": p.clientSecret}, "", &credentials); err != nil {
		return "", err
	}
	if !credentials.Success || credentials.Data.AccessToken == "" || credentials.Data.ExpiresIn <= 0 ||
		!strings.EqualFold(credentials.Data.TokenType, "bearer") {
		return "", errClientAuth
	}
	p.token = credentials.Data.AccessToken
	p.tokenExpiry = time.Now().Add(time.Duration(min(credentials.Data.ExpiresIn, 600)-20) * time.Second)
	return p.token, nil
}

func (p *provider) release(w http.ResponseWriter, r *http.Request) {
	if subtle.ConstantTimeCompare([]byte(r.Header.Get("Authorization")), []byte("Bearer "+p.providerKey)) != 1 {
		write(w, http.StatusUnauthorized, map[string]string{"error": "Provider credentials are required"})
		return
	}
	var input verification
	var extra any
	decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&input); err != nil || decoder.Decode(&extra) != io.EOF ||
		input.Principal != p.principal || strings.TrimSpace(input.Purpose) == "" ||
		(input.Operation != "" && input.Operation != "read") || (input.GrantID != "" && uuid.Validate(input.GrantID) != nil) {
		write(w, http.StatusBadRequest, map[string]string{"error": "Invalid synthetic record request"})
		return
	}
	value, exists := map[string]string{"student.programme": "Computer Science — synthetic",
		"student.name": "Taylor Example — synthetic", "student.grade": "A — synthetic"}[input.Field]
	if !exists {
		write(w, http.StatusForbidden, map[string]string{"error": "Field is unavailable"})
		return
	}
	input.Operation = "read"
	ctx, cancel := context.WithTimeout(r.Context(), 12*time.Second)
	defer cancel()
	token, err := p.clientToken(ctx, "")
	if err != nil {
		write(w, http.StatusServiceUnavailable, map[string]string{"error": "Could not authenticate to the consent service"})
		return
	}
	var decision struct {
		Success bool `json:"success"`
		Data    struct {
			Allowed   *bool  `json:"allowed"`
			ConsentID string `json:"consent_id"`
			Reason    string `json:"reason"`
		} `json:"data"`
	}
	err = p.post(ctx, "/verify", input, token, &decision)
	if errors.Is(err, errClientAuth) {
		token, err = p.clientToken(ctx, token)
		if err == nil {
			err = p.post(ctx, "/verify", input, token, &decision)
		}
	}
	if err != nil || !decision.Success || decision.Data.Allowed == nil || decision.Data.Reason == "" {
		write(w, http.StatusServiceUnavailable, map[string]string{"error": "Could not verify permission"})
		return
	}
	if !*decision.Data.Allowed {
		write(w, http.StatusForbidden, map[string]string{"error": "Consent does not authorize this field", "reason": decision.Data.Reason})
		return
	}
	allowedID, err := uuid.Parse(decision.Data.ConsentID)
	requestedID := uuid.Nil
	if input.GrantID != "" {
		requestedID, _ = uuid.Parse(input.GrantID)
	}
	if err != nil || allowedID == uuid.Nil || decision.Data.Reason != "matching_active_grant" ||
		(input.GrantID != "" && allowedID != requestedID) {
		write(w, http.StatusServiceUnavailable, map[string]string{"error": "Could not verify permission"})
		return
	}
	write(w, http.StatusOK, map[string]string{"field": input.Field, "value": value, "consent_id": decision.Data.ConsentID})
}

func main() {
	base := strings.TrimRight(os.Getenv("DEPA_API_URL"), "/")
	endpoint, err := url.Parse(base)
	if err != nil || endpoint.Host == "" || endpoint.User != nil || endpoint.RawQuery != "" ||
		(endpoint.Scheme != "https" && !(endpoint.Scheme == "http" &&
			(endpoint.Hostname() == "127.0.0.1" || endpoint.Hostname() == "localhost" || endpoint.Hostname() == "api"))) {
		log.Fatal("DEPA_API_URL must be HTTPS or a local demo address")
	}
	p := provider{client: &http.Client{Timeout: 8 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }},
		baseURL: base, clientID: os.Getenv("DEMO_CLIENT_ID"), clientSecret: os.Getenv("DEMO_CLIENT_SECRET"),
		providerKey: os.Getenv("DEMO_PROVIDER_KEY"), principal: os.Getenv("DEMO_PRINCIPAL_ID")}
	if p.clientID == "" || p.clientSecret == "" || len(p.providerKey) < 32 || p.principal == "" {
		log.Fatal("Synthetic provider requires its client credentials, provider key, and principal")
	}
	addr := os.Getenv("DEMO_BIND")
	if addr == "" {
		addr = "127.0.0.1:18081"
	}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", func(w http.ResponseWriter, _ *http.Request) { write(w, 200, map[string]string{"status": "healthy"}) })
	mux.HandleFunc("POST /records/release", p.release)
	server := &http.Server{Addr: addr, Handler: mux, ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 10 * time.Second, WriteTimeout: 20 * time.Second, IdleTimeout: 30 * time.Second}
	log.Fatal(server.ListenAndServe())
}
