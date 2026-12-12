package services

import (
	"context"
	"depa-consent-backend/models"
	"errors"
)

// CreateConsent validates and persists a consent record.
// It uses geo detection to set region and an IAB helper to produce a TC string.
func CreateConsent(ctx context.Context, c models.Consent, ipAddr string, actor models.AuditActor) (*models.Consent, error) {
	if c.UserID == "" {
		return nil, errors.New("user_id is required")
	}
	// detect region (best-effort)
	region, _ := DetectRegionFromIP(ipAddr)
	if region != "" {
		c.Region = region
	}
	// generate a best-effort TCString
	tc := GenerateTCString(c.Purposes, c.Vendors)
	c.TCString = tc
	if c.PolicyVersion == "" {
		c.PolicyVersion = "1.0"
	}
	created, err := models.CreateAuditedConsent(ctx, c, actor)
	if err != nil {
		return nil, err
	}

	// Publish consent created event
	PublishConsentCreated(created.UserID, created.ID, map[string]interface{}{
		"purposes":       created.Purposes,
		"vendors":        created.Vendors,
		"region":         created.Region,
		"policy_version": created.PolicyVersion,
	})

	return created, nil
}

func RevokeConsentByID(ctx context.Context, id string, actor models.AuditActor) (*models.Consent, error) {
	if id == "" {
		return nil, errors.New("id required")
	}

	revoked, err := models.RevokeConsent(ctx, id, actor)
	if err != nil {
		return nil, err
	}

	// Publish consent revoked event
	PublishConsentRevoked(revoked.UserID, revoked.ID, map[string]interface{}{
		"revoked_at": revoked.WithdrawnAt,
		"reason":     "user_requested",
	})

	return revoked, nil
}

func ListConsentsForUser(userID string) ([]models.Consent, error) {
	if userID == "" {
		return nil, errors.New("user_id required")
	}
	return models.GetConsentsByUserID(userID)
}
