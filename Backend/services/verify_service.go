package services

import (
	"depa-consent-backend/models"
	"errors"

	"github.com/jackc/pgx/v5"
)

func VerifyConsent(client *models.Client, userID, assetKey, purpose, action string) (map[string]interface{}, error) {
	if client.OrganizationID == "" {
		return map[string]interface{}{"allowed": false}, nil
	}
	grantID, err := models.CheckConsentArtifact(client.OrganizationID, client.ID, userID, assetKey, purpose, action)
	if errors.Is(err, pgx.ErrNoRows) {
		return map[string]interface{}{"allowed": false}, nil
	}
	if err != nil {
		return nil, err
	}
	return map[string]interface{}{"allowed": true, "consent_id": grantID}, nil
}
