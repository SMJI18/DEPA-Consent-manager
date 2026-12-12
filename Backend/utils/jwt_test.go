package utils

import (
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

func TestClientJWTClaims(t *testing.T) {
	const secret = "synthetic-test-signing-key-for-client-claims"
	valid, err := GenerateClientJWT("fixture-client", secret, 7, time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	if id, version, err := ValidateClientJWT(valid, secret); err != nil || id != "fixture-client" || version != 7 {
		t.Fatalf("valid token rejected: %s %d %v", id, version, err)
	}
	expired, err := GenerateClientJWT("fixture-client", secret, 7, -time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	wrongAudience := clientClaims{
		Type: "client_access", SecretVersion: 7,
		RegisteredClaims: jwt.RegisteredClaims{Subject: "fixture-client", Issuer: clientIssuer, Audience: jwt.ClaimStrings{"wrong-service"},
			IssuedAt: jwt.NewNumericDate(time.Now()), ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Minute))},
	}
	wrong, err := jwt.NewWithClaims(jwt.SigningMethodHS256, wrongAudience).SignedString([]byte(secret))
	if err != nil {
		t.Fatal(err)
	}
	for label, token := range map[string]string{"expired": expired, "audience": wrong, "opaque user session": "synthetic-user-session", "empty": ""} {
		t.Run(label, func(t *testing.T) {
			if _, _, err := ValidateClientJWT(token, secret); err == nil {
				t.Fatal("invalid token accepted")
			}
		})
	}
	if _, _, err := ValidateClientJWT(valid, "another-secret"); err == nil {
		t.Fatal("signature was not checked")
	}
}

func TestPasswordHash(t *testing.T) {
	const password = "synthetic-password-for-hash-test"
	hash, err := HashPassword(password)
	if err != nil {
		t.Fatal(err)
	}
	if hash == password || !CheckPasswordHash(password, hash) || CheckPasswordHash("different", hash) {
		t.Fatal("password verification did not match bcrypt semantics")
	}
}
