package models

import (
	"context"
	"encoding/json"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

type Asset struct {
	ID               string    `json:"id"`
	OrgID            string    `json:"org_id"`
	AssetKey         string    `json:"asset_key"`
	Description      string    `json:"description"`
	SensitivityLevel int       `json:"sensitivity_level"`
	CreatedAt        time.Time `json:"created_at"`
}

type ConsentArtifact struct {
	RequesterName  string                 `json:"requester_name"`
	ID             string                 `json:"id"`
	UserID         string                 `json:"user_id"`
	Scope          string                 `json:"scope"`
	Attributes     map[string]interface{} `json:"attributes"`
	Purpose        string                 `json:"purpose"`
	AllowedActions map[string]interface{} `json:"allowed_actions"`
	ValidFrom      time.Time              `json:"valid_from"`
	ValidTo        *time.Time             `json:"valid_to"`
	Status         string                 `json:"status"`
	Version        int                    `json:"version"`
	CreatedAt      time.Time              `json:"created_at"`
}

// CreateAsset creates a new data asset
func CreateAsset(a Asset) (*Asset, error) {
	db, err := getDB()
	if err != nil {
		return nil, err
	}

	a.ID = uuid.NewString()
	a.CreatedAt = time.Now().UTC()

	_, err = db.Exec(context.Background(),
		`INSERT INTO data_assets (id, org_id, asset_key, description, sensitivity_level, created_at)
		 VALUES ($1, $2, $3, $4, $5, $6)`,
		a.ID, a.OrgID, a.AssetKey, a.Description, a.SensitivityLevel, a.CreatedAt)

	if err != nil {
		return nil, err
	}

	return &a, nil
}

// GetAssets retrieves all assets for an organization
func GetAssets() ([]Asset, error) {
	db, err := getDB()
	if err != nil {
		return nil, err
	}

	rows, err := db.Query(context.Background(),
		`SELECT id, org_id, asset_key, description, sensitivity_level, created_at 
		 FROM data_assets ORDER BY created_at DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	assets := []Asset{}
	for rows.Next() {
		var asset Asset
		err := rows.Scan(&asset.ID, &asset.OrgID, &asset.AssetKey, &asset.Description,
			&asset.SensitivityLevel, &asset.CreatedAt)
		if err != nil {
			return nil, err
		}
		assets = append(assets, asset)
	}

	return assets, rows.Err()
}

// GetAssetsByOrg retrieves assets for a specific organization
func GetAssetsByOrg(orgID string) ([]Asset, error) {
	db, err := getDB()
	if err != nil {
		return nil, err
	}

	rows, err := db.Query(context.Background(),
		`SELECT id, org_id, asset_key, description, sensitivity_level, created_at 
		 FROM data_assets WHERE org_id = $1 ORDER BY created_at DESC`, orgID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	assets := []Asset{}
	for rows.Next() {
		var asset Asset
		err := rows.Scan(&asset.ID, &asset.OrgID, &asset.AssetKey, &asset.Description,
			&asset.SensitivityLevel, &asset.CreatedAt)
		if err != nil {
			return nil, err
		}
		assets = append(assets, asset)
	}

	return assets, rows.Err()
}

// CreateConsentArtifact creates a new consent artifact for attribute-level consent
func CreateConsentArtifact(ca ConsentArtifact) (*ConsentArtifact, error) {
	db, err := getDB()
	if err != nil {
		return nil, err
	}

	ca.ID = uuid.NewString()
	ca.CreatedAt = time.Now().UTC()
	if ca.ValidFrom.IsZero() {
		ca.ValidFrom = ca.CreatedAt
	}
	if ca.Status == "" {
		ca.Status = "active"
	}
	if ca.Version == 0 {
		ca.Version = 1
	}

	attributesJSON, _ := json.Marshal(ca.Attributes)
	allowedActionsJSON, _ := json.Marshal(ca.AllowedActions)

	_, err = db.Exec(context.Background(),
		`INSERT INTO consent_artifacts (id, user_id, scope, attributes, purpose, allowed_actions, valid_from, valid_to, status, version, created_at)
		 VALUES ($1, $2, $3, $4::jsonb, $5, $6::jsonb, $7, $8, $9, $10, $11)`,
		ca.ID, ca.UserID, ca.Scope, string(attributesJSON), ca.Purpose,
		string(allowedActionsJSON), ca.ValidFrom, ca.ValidTo, ca.Status, ca.Version, ca.CreatedAt)

	if err != nil {
		return nil, err
	}

	return &ca, nil
}

// CheckConsentArtifact checks if user has consent for specific asset, purpose, and action
func CheckConsentArtifact(organizationID, clientRecordID, userID, assetKey, purpose, action string) (string, error) {
	db, err := getDB()
	if err != nil {
		return "", err
	}
	var grantID string
	err = db.QueryRow(context.Background(), `SELECT ca.id FROM consent_artifacts ca
		 JOIN consent_requests r ON r.id = ca.request_id AND r.status = 'approved'
		 JOIN organizations o ON o.id = $1 AND o.status = 'approved'
		 WHERE ca.user_id = $3 AND ca.status = 'active'
		   AND ca.scope = $4 AND ca.purpose = $5
		   AND ca.valid_from <= CURRENT_TIMESTAMP AT TIME ZONE 'UTC'
		   AND (ca.valid_to IS NULL OR ca.valid_to > CURRENT_TIMESTAMP AT TIME ZONE 'UTC')
		   AND ca.allowed_actions->>$6 = 'true'
		   AND ((r.requester_type = 'organization' AND r.requester_id = $1)
		     OR (r.requester_type = 'client' AND r.requester_id = $2))
	   ORDER BY ca.created_at DESC LIMIT 1`, organizationID, clientRecordID, userID, assetKey, purpose, action).Scan(&grantID)
	return grantID, err
}

// GetConsentArtifactsByUser retrieves consent artifacts for a user
func GetConsentArtifactsByUser(userID string) ([]ConsentArtifact, error) {
	db, err := getDB()
	if err != nil {
		return nil, err
	}

	rows, err := db.Query(context.Background(),
		`SELECT id, user_id, scope, attributes, purpose, allowed_actions, valid_from, valid_to, status, version, created_at,
		        COALESCE((SELECT o.name FROM consent_requests r JOIN organizations o ON o.id = r.requester_id
		          WHERE r.id = consent_artifacts.request_id AND r.requester_type = 'organization'), '')
		 FROM consent_artifacts WHERE user_id = $1 ORDER BY created_at DESC`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	artifacts := []ConsentArtifact{}
	for rows.Next() {
		var artifact ConsentArtifact
		var attributesJSON, allowedActionsJSON string

		err := rows.Scan(&artifact.ID, &artifact.UserID, &artifact.Scope, &attributesJSON,
			&artifact.Purpose, &allowedActionsJSON, &artifact.ValidFrom, &artifact.ValidTo,
			&artifact.Status, &artifact.Version, &artifact.CreatedAt, &artifact.RequesterName)
		if err != nil {
			return nil, err
		}

		json.Unmarshal([]byte(attributesJSON), &artifact.Attributes)
		json.Unmarshal([]byte(allowedActionsJSON), &artifact.AllowedActions)
		artifacts = append(artifacts, artifact)
	}

	return artifacts, rows.Err()
}

// RevokeConsentArtifact revokes a consent artifact
func RevokeConsentArtifact(id, userID string) error {
	db, err := getDB()
	if err != nil {
		return err
	}

	result, err := db.Exec(context.Background(),
		`UPDATE consent_artifacts SET status = 'revoked' WHERE id = $1 AND user_id = $2`, id, userID)
	if err == nil && result.RowsAffected() == 0 {
		return pgx.ErrNoRows
	}
	return err
}
