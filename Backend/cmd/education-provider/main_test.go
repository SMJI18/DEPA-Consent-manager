package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

type testTransport func(*http.Request) (*http.Response, error)

func (transport testTransport) RoundTrip(request *http.Request) (*http.Response, error) {
	return transport(request)
}

func TestProviderCachesOnlyCredentialsAndFailsClosed(t *testing.T) {
	var tokens, checks int
	allow, online := true, true
	const grantID = "11111111-1111-4111-8111-111111111111"
	transport := testTransport(func(r *http.Request) (*http.Response, error) {
		if !online {
			return nil, errors.New("fixture consent service unavailable")
		}
		body := ""
		if r.URL.Path == "/auth/token" {
			tokens++
			body = `{"success":true,"data":{"access_token":"synthetic","expires_in":600,"token_type":"bearer"}}`
		} else {
			checks++
			body = fmt.Sprintf(`{"success":true,"data":{"allowed":%t,"consent_id":%q,"reason":"matching_active_grant"}}`, allow, grantID)
		}
		return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(body))}, nil
	})
	p := provider{client: &http.Client{Transport: transport}, baseURL: "https://provider.example.test", providerKey: "local-test-key", principal: "synthetic"}
	release := func() *httptest.ResponseRecorder {
		request := httptest.NewRequest(http.MethodPost, "/records/release",
			strings.NewReader(`{"user_id":"synthetic","asset_key":"student.programme","purpose":"verification"}`))
		request.Header.Set("Authorization", "Bearer local-test-key")
		response := httptest.NewRecorder()
		p.release(response, request)
		return response
	}
	if result := release(); result.Code != http.StatusOK || !strings.Contains(result.Body.String(), "Computer Science") {
		t.Fatalf("initial allowed decision: %d", result.Code)
	}
	allow = false
	if result := release(); result.Code != http.StatusForbidden || strings.Contains(result.Body.String(), "Computer Science") {
		t.Fatalf("changed decision was not enforced: %d", result.Code)
	}
	if tokens != 1 || checks != 2 {
		t.Fatalf("tokens=%d verification checks=%d", tokens, checks)
	}
	online = false
	if result := release(); result.Code != http.StatusServiceUnavailable || strings.Contains(result.Body.String(), "Computer Science") {
		t.Fatalf("unavailable API did not fail closed: %d", result.Code)
	}
}

func TestProviderRejectsUnconfirmedDecisions(t *testing.T) {
	const grantID = "11111111-1111-4111-8111-111111111111"
	cases := map[string]string{
		"failed envelope":       `{"success":false,"data":{"allowed":true,"consent_id":"` + grantID + `","reason":"matching_active_grant"}}`,
		"missing allowed flag":  `{"success":true,"data":{"consent_id":"` + grantID + `","reason":"matching_active_grant"}}`,
		"unexpected reason":     `{"success":true,"data":{"allowed":true,"consent_id":"` + grantID + `","reason":"other"}}`,
		"mismatched grant":      `{"success":true,"data":{"allowed":true,"consent_id":"22222222-2222-4222-8222-222222222222","reason":"matching_active_grant"}}`,
		"invalid response body": `{"success":true,"data":{"allowed":true,"consent_id":"` + grantID + `","reason":"matching_active_grant"}} null`,
		"timeout":               "",
	}
	for name, payload := range cases {
		t.Run(name, func(t *testing.T) {
			transport := testTransport(func(r *http.Request) (*http.Response, error) {
				if r.URL.Path == "/auth/token" {
					return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(`{"success":true,"data":{"access_token":"synthetic","expires_in":600,"token_type":"bearer"}}`))}, nil
				}
				if payload == "" {
					return nil, context.DeadlineExceeded
				}
				return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(payload))}, nil
			})
			p := provider{client: &http.Client{Transport: transport}, baseURL: "https://consent.example.test", providerKey: "synthetic-key", principal: "synthetic"}
			req := httptest.NewRequest(http.MethodPost, "/records/release", strings.NewReader(
				`{"user_id":"synthetic","asset_key":"student.programme","purpose":"verification","grant_id":"`+grantID+`"}`))
			req.Header.Set("Authorization", "Bearer synthetic-key")
			response := httptest.NewRecorder()
			p.release(response, req)
			if response.Code != http.StatusServiceUnavailable || strings.Contains(response.Body.String(), "Computer Science") {
				t.Fatalf("expected a closed release, got %d", response.Code)
			}
		})
	}
}
