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
	if len(client.AllowedScopes) == 0 {
		client.AllowedScopes = []string{"verify_consent"}
	}
	if len(client.AllowedScopes) != 1 || client.AllowedScopes[0] != "verify_consent" {
		utils.ErrorResponse(c, http.StatusBadRequest, "Unsupported client scope")
		return
	}
	created, err := models.CreateClient(c.Request.Context(), client, actorFor(c))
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
	client, err := models.RotateClientSecret(c.Request.Context(), c.Param("id"), hash, actorFor(c))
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
	limit, offset, paged, valid := pageParams(c)
	if !valid {
		return
	}
	status := c.Query("status")
	if paged || status != "" {
		if status != "" && status != "active" && status != "suspended" && status != "revoked" {
			utils.ErrorResponse(c, http.StatusBadRequest, "Invalid client status")
			return
		}
		clients, err := models.ClientsPage(c.Request.Context(), status, limit+1, offset)
		if err != nil {
			utils.ErrorResponse(c, http.StatusServiceUnavailable, "Could not list clients")
			return
		}
		writePage(c, clients, limit, offset)
		return
	}
	clients, err := models.GetClients()
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, "Could not list clients")
		return
	}
	utils.SuccessResponse(c, clients)
}

func SetClientStatus(c *gin.Context) {
	var body struct {
		Status string `json:"status" binding:"required,oneof=active suspended revoked"`
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		utils.ErrorResponse(c, http.StatusBadRequest, "Invalid client status")
		return
	}
	client, err := models.SetClientStatus(c.Request.Context(), c.Param("id"), body.Status, actorFor(c))
	if errors.Is(err, pgx.ErrNoRows) {
		utils.ErrorResponse(c, http.StatusConflict, "This client status cannot be changed")
		return
	}
	if err != nil {
		utils.ErrorResponse(c, http.StatusInternalServerError, "Could not update the client")
		return
	}
	utils.SuccessResponse(c, client)
}
