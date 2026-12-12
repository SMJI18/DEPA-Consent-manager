package models

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"github.com/google/uuid"
)

var ErrDuplicateAsset = errors.New("this institution already has a data field with that key")

type Asset struct {
	ID               string    `json:"id"`
	OrgID            string    `json:"org_id"`
	AssetKey         string    `json:"asset_key"`
	Description      string    `json:"description"`
	SensitivityLevel int       `json:"sensitivity_level"`
	CreatedAt        time.Time `json:"created_at"`
}

type ConsentArtifact struct {
	RequestID       *string                `json:"request_id,omitempty"`
	RequesterName   string                 `json:"requester_name"`
	ID              string                 `json:"id"`
	UserID          string                 `json:"user_id"`
	Scope           string                 `json:"scope"`
	Attributes      map[string]interface{} `json:"attributes"`
	Purpose         string                 `json:"purpose"`
	AllowedActions  map[string]interface{} `json:"allowed_actions"`
	ValidFrom       time.Time              `json:"valid_from"`
	ValidTo         *time.Time             `json:"valid_to"`
	Status          string                 `json:"status"`
	LifecycleStatus string                 `json:"lifecycle_status,omitempty"`
	Version         int                    `json:"version"`
	CreatedAt       time.Time              `json:"created_at"`
}

// CreateAsset creates a new data asset
func CreateAsset(a Asset) (*Asset, error) {
	db, err := getDB()
	if err != nil {
		return nil, err
	}

	a.ID = uuid.NewString()
	a.CreatedAt = time.Now().UTC()
	ctx := context.Background()
	tx, err := db.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)
	// A second request takes a fresh snapshot after acquiring the lock.
	if _, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock(hashtextextended(($1::uuid)::text || ':' || $2,72))`, a.OrgID, a.AssetKey); err != nil {
		return nil, err
	}
	result, err := tx.Exec(ctx,
		`INSERT INTO data_assets (id, org_id, asset_key, description, sensitivity_level, created_at)
		 SELECT $1, $2, $3, $4, $5, $6
		 WHERE NOT EXISTS (SELECT 1 FROM data_assets WHERE org_id=$2 AND asset_key=$3)`,
		a.ID, a.OrgID, a.AssetKey, a.Description, a.SensitivityLevel, a.CreatedAt)
	if err != nil {
		return nil, err
	}
	if result.RowsAffected() == 0 {
		return nil, ErrDuplicateAsset
	}

	return &a, tx.Commit(ctx)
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
		`SELECT id, org_id, asset_key, description, sensitivity_level, created_at FROM (
			SELECT DISTINCT ON (asset_key) id, org_id, asset_key, description, sensitivity_level, created_at
			FROM data_assets WHERE org_id=$1
			ORDER BY asset_key, sensitivity_level DESC NULLS LAST, created_at DESC, id DESC
		 ) catalog ORDER BY created_at DESC, id DESC`, orgID)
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
const effectiveGrantStatus = `CASE WHEN ca.status IN ('active','suspended')
	AND ca.valid_to <= statement_timestamp() AT TIME ZONE 'UTC' THEN 'expired' ELSE ca.status END`

const grantAccessStatus = `CASE WHEN ` + effectiveGrantStatus + `='active'
	AND (r.status IS DISTINCT FROM 'approved' OR o.status IS DISTINCT FROM 'approved'
	OR (r.requester_type='client' AND client.status IS DISTINCT FROM 'active')
	OR u.status IS DISTINCT FROM 'active' OR ca.valid_from > statement_timestamp() AT TIME ZONE 'UTC')
	THEN 'unavailable' ELSE ` + effectiveGrantStatus + ` END`

const grantOrganizations = ` LEFT JOIN consent_requests r ON r.id=ca.request_id AND r.user_id=ca.user_id
	LEFT JOIN api_clients client ON r.requester_type='client' AND client.id=r.requester_id
	LEFT JOIN organizations o ON o.id=CASE WHEN r.requester_type='organization' THEN r.requester_id ELSE client.organization_id END
	LEFT JOIN users u ON u.id=ca.user_id `

const activeGrantQuery = `SELECT ca.id FROM consent_artifacts ca
	JOIN consent_requests r ON r.id = ca.request_id AND r.user_id=ca.user_id AND r.status = 'approved'
	JOIN organizations o ON o.id = $1 AND o.status = 'approved'
	JOIN users u ON u.id = ca.user_id AND u.status = 'active'
	WHERE ca.user_id = $3 AND ca.status = 'active'
	  AND ca.scope = $4 AND ca.purpose = $5
	  AND ca.valid_from <= statement_timestamp() AT TIME ZONE 'UTC'
	  AND (ca.valid_to IS NULL OR ca.valid_to > statement_timestamp() AT TIME ZONE 'UTC')
	  AND ca.allowed_actions->>$6 = 'true'
	  AND ((r.requester_type = 'organization' AND r.requester_id = $1)
	    OR (r.requester_type = 'client' AND r.requester_id = $2))`

func CheckConsentArtifact(organizationID, clientRecordID, userID, assetKey, purpose, action string) (string, error) {
	db, err := getDB()
	if err != nil {
		return "", err
	}
	var id string
	err = db.QueryRow(context.Background(), activeGrantQuery+` ORDER BY ca.created_at DESC LIMIT 1`,
		organizationID, clientRecordID, userID, assetKey, purpose, action).Scan(&id)
	return id, err
}

// GetConsentArtifactsByUser retrieves consent artifacts for a user
func GetConsentArtifactsByUser(userID string) ([]ConsentArtifact, error) {
	return ConsentArtifactsPage(context.Background(), userID, 0, 0)
}

func ConsentArtifactsPage(ctx context.Context, userID string, limit, offset int) ([]ConsentArtifact, error) {
	db, err := getDB()
	if err != nil {
		return nil, err
	}

	rows, err := db.Query(ctx,
		`SELECT ca.id, ca.user_id, ca.scope, ca.attributes, ca.purpose, ca.allowed_actions, ca.valid_from, ca.valid_to,
		        `+grantAccessStatus+`, `+effectiveGrantStatus+`,
		        ca.version, ca.created_at, COALESCE(o.name,''), ca.request_id
		 FROM consent_artifacts ca`+grantOrganizations+`WHERE ca.user_id = $1 ORDER BY ca.created_at DESC,ca.id DESC LIMIT NULLIF($2,0) OFFSET $3`, userID, limit, offset)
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
			&artifact.Status, &artifact.LifecycleStatus, &artifact.Version, &artifact.CreatedAt, &artifact.RequesterName, &artifact.RequestID)
		if err != nil {
			return nil, err
		}

		json.Unmarshal([]byte(attributesJSON), &artifact.Attributes)
		json.Unmarshal([]byte(allowedActionsJSON), &artifact.AllowedActions)
		artifacts = append(artifacts, artifact)
	}

	return artifacts, rows.Err()
}

func CountActiveGrants(ctx context.Context, userID string) (int, error) {
	db, err := getDB()
	if err != nil {
		return 0, err
	}
	var count int
	err = db.QueryRow(ctx, `SELECT count(*) FROM consent_artifacts ca`+grantOrganizations+
		`WHERE ca.user_id=$1 AND `+grantAccessStatus+`='active'`, userID).Scan(&count)
	return count, err
}

// RevokeConsentArtifact revokes a consent artifact
func RevokeConsentArtifact(id, userID string) error {
	_, err := ChangeGrantState(context.Background(), id, false, "revoke", AuditActor{ID: userID, Kind: "user", Role: "end_user"})
	return err
}
