package controllers

import (
	"crypto/rand"
	"encoding/base64"
	"errors"
	"net/http"
	"strings"

	"depa-consent-backend/models"
	"depa-consent-backend/utils"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

func clientSecret() (string, string, error) {
	var bytes [32]byte
	if _, err := rand.Read(bytes[:]); err != nil {
		return "", "", err
	}
	secret := base64.RawURLEncoding.EncodeToString(bytes[:])
	hash, err := utils.HashPassword(secret)
	return secret, hash, err
}

func CreateClient(c *gin.Context) {
	var client models.Client
	if err := c.ShouldBindJSON(&client); err != nil || strings.TrimSpace(client.Name) == "" {
		utils.ErrorResponse(c, http.StatusBadRequest, "Enter a client name")
		return
	}
	if _, err := uuid.Parse(client.OrganizationID); err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "Choose an approved organization")
		return
	}
	secret, hash, err := clientSecret()
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, "Could not create the client secret")
		return
	}
	client.ClientID = "client-" + uuid.NewString()
	client.ClientSecretHash = hash
	client.AllowedScopes = []string{"verify_consent"}
	created, err := models.CreateClient(client)
	if errors.Is(err, pgx.ErrNoRows) {
		utils.ErrorResponse(c, http.StatusBadRequest, "Choose an approved organization")
		return
	}
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, "Could not create the client")
		return
	}
	c.Header("Cache-Control", "no-store")
	utils.SuccessResponse(c, gin.H{"client": created, "client_secret": secret})
}

func RotateClientSecret(c *gin.Context) {
	secret, hash, err := clientSecret()
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, "Could not create the client secret")
		return
	}
	client, err := models.RotateClientSecret(c.Param("id"), hash)
	if errors.Is(err, pgx.ErrNoRows) {
		utils.ErrorResponse(c, http.StatusNotFound, "Client not found")
		return
	}
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, "Could not rotate the secret")
		return
	}
	c.Header("Cache-Control", "no-store")
	utils.SuccessResponse(c, gin.H{"client": client, "client_secret": secret})
}

func GetClients(c *gin.Context) {
	clients, err := models.GetClients()
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, "Could not list clients")
		return
	}
	utils.SuccessResponse(c, clients)
}
