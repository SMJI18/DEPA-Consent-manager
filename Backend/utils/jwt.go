package utils

import (
	"time"

	"github.com/golang-jwt/jwt/v5"
)

func GenerateJWT(userID, userType, secret string, duration time.Duration) (string, error) {
	claims := jwt.MapClaims{
		"user_id":   userID,
		"user_type": userType,
		"exp":       time.Now().Add(duration).Unix(),
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(secret))
}

func ValidateJWT(tokenStr, secret string) (string, string, error) {
	token, err := jwt.Parse(tokenStr, func(token *jwt.Token) (interface{}, error) {
		return []byte(secret), nil
	}, jwt.WithValidMethods([]string{"HS256"}), jwt.WithExpirationRequired())
	if err != nil || !token.Valid {
		return "", "", err
	}
	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok {
		return "", "", err
	}
	userID, _ := claims["user_id"].(string)
	userType, _ := claims["user_type"].(string)
	return userID, userType, nil
}

func GenerateClientJWT(clientID, secret string, version int, duration time.Duration) (string, error) {
	claims := jwt.MapClaims{
		"client_id":      clientID,
		"secret_version": version,
		"exp":            time.Now().Add(duration).Unix(),
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(secret))
}

func ValidateClientJWT(tokenStr, secret string) (string, int, error) {
	token, err := jwt.Parse(tokenStr, func(token *jwt.Token) (interface{}, error) {
		return []byte(secret), nil
	}, jwt.WithValidMethods([]string{"HS256"}), jwt.WithExpirationRequired())
	if err != nil || !token.Valid {
		return "", 0, err
	}
	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok {
		return "", 0, err
	}
	clientID, _ := claims["client_id"].(string)
	version, _ := claims["secret_version"].(float64)
	return clientID, int(version), nil
}
