package utils

import (
	"errors"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

const clientIssuer = "depa-consent-manager"
const clientAudience = "depa-consent-verification"

type clientClaims struct {
	Type          string `json:"token_type"`
	SecretVersion int    `json:"secret_version"`
	jwt.RegisteredClaims
}

func GenerateClientJWT(clientID, secret string, version int, duration time.Duration) (string, error) {
	now := time.Now().UTC()
	claims := clientClaims{
		Type: "client_access", SecretVersion: version,
		RegisteredClaims: jwt.RegisteredClaims{
			Subject: clientID, Issuer: clientIssuer, Audience: jwt.ClaimStrings{clientAudience},
			IssuedAt: jwt.NewNumericDate(now), ExpiresAt: jwt.NewNumericDate(now.Add(duration)),
		},
	}
	return jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString([]byte(secret))
}

func ValidateClientJWT(tokenStr, secret string) (string, int, error) {
	claims := &clientClaims{}
	_, err := jwt.ParseWithClaims(tokenStr, claims, func(*jwt.Token) (interface{}, error) {
		return []byte(secret), nil
	}, jwt.WithValidMethods([]string{"HS256"}), jwt.WithExpirationRequired(), jwt.WithIssuedAt(),
		jwt.WithIssuer(clientIssuer), jwt.WithAudience(clientAudience))
	if err != nil {
		return "", 0, err
	}
	if claims.Type != "client_access" || claims.Subject == "" || claims.SecretVersion < 1 || claims.IssuedAt == nil {
		return "", 0, errors.New("invalid client claims")
	}
	return claims.Subject, claims.SecretVersion, nil
}
