package models

import (
	"context"
	"encoding/json"
	"errors"
	"github.com/jackc/pgx/v5"
	"slices"
	"time"

	"github.com/google/uuid"
)

type ConsentRequest struct {
	ActiveFields    int                    `json:"active_fields"`
	RequesterName   string                 `json:"requester_name"`
	RecipientName   string                 `json:"recipient_name"`
	ID              string                 `json:"id"`
	RequesterID     string                 `json:"requester_id"`   // Client ID or Organization ID
	RequesterType   string                 `json:"requester_type"` // "client" or "organization"
	UserID          string                 `json:"user_id"`
	AssetKeys       []string               `json:"asset_keys"`
	Purposes        []string               `json:"purposes"`
	Actions         []string               `json:"actions"`
	Attributes      map[string]interface{} `json:"attributes"`
	Status          string                 `json:"status"` // "pending", "approved", "rejected", "expired"
	RequestMessage  string                 `json:"request_message"`
	ResponseMessage string                 `json:"response_message"`
	ExpiresAt       *time.Time             `json:"expires_at"`
	CreatedAt       time.Time              `json:"created_at"`
	UpdatedAt       time.Time              `json:"updated_at"`
	ApprovedAt      *time.Time             `json:"approved_at"`
	RejectedAt      *time.Time             `json:"rejected_at"`
}

// CreateConsentRequest creates a new consent request
func CreateConsentRequest(req ConsentRequest) (*ConsentRequest, error) {
	db, err := getDB()
	if err != nil {
		return nil, err
	}

	req.ID = uuid.NewString()
	now := time.Now().UTC()
	req.CreatedAt = now
	req.UpdatedAt = now

	req.Status = "pending"

	// Set default expiration to 7 days if not specified
	if req.ExpiresAt == nil {
		expiresAt := now.Add(7 * 24 * time.Hour)
		req.ExpiresAt = &expiresAt
	}

	assetKeysJSON, _ := json.Marshal(req.AssetKeys)
	purposesJSON, _ := json.Marshal(req.Purposes)
	actionsJSON, _ := json.Marshal(req.Actions)
	attributesJSON, _ := json.Marshal(req.Attributes)

	_, err = db.Exec(context.Background(),
		`INSERT INTO consent_requests (id, requester_id, requester_type, user_id, asset_keys, purposes, actions, attributes, status, request_message, expires_at, created_at, updated_at)
		 VALUES ($1, $2, $3, $4, $5::jsonb, $6::jsonb, $7::jsonb, $8::jsonb, $9, $10, $11, $12, $13)`,
		req.ID, req.RequesterID, req.RequesterType, req.UserID,
		string(assetKeysJSON), string(purposesJSON), string(actionsJSON), string(attributesJSON),
		req.Status, req.RequestMessage, req.ExpiresAt, req.CreatedAt, req.UpdatedAt)

	if err != nil {
		return nil, err
	}

	// Create audit log for consent request creation
	CreateAuditLog(req.RequesterType+":"+req.RequesterID, "consent_request_created",
		&req.ID, stringPtr("consent_request"), map[string]interface{}{
			"user_id":    req.UserID,
			"asset_keys": req.AssetKeys,
			"purposes":   req.Purposes,
			"actions":    req.Actions,
		})

	// Note: Real-time event publishing moved to service layer to avoid import cycle

	return &req, nil
}

// GetConsentRequestsByUser retrieves consent requests for a user
func GetConsentRequestsByUser(userID string) ([]ConsentRequest, error) {
	db, err := getDB()
	if err != nil {
		return nil, err
	}

	rows, err := db.Query(context.Background(),
		`SELECT id, requester_id, requester_type, user_id, asset_keys, purposes, actions, COALESCE(attributes, 'null'::jsonb),
		        CASE WHEN status = 'pending' AND expires_at <= CURRENT_TIMESTAMP AT TIME ZONE 'UTC' THEN 'expired' ELSE status END,
		        COALESCE(request_message, ''), COALESCE(response_message, ''), expires_at, created_at, updated_at, approved_at, rejected_at,
		        COALESCE((SELECT name FROM organizations WHERE id = consent_requests.requester_id AND requester_type = 'organization'), ''),
		        COALESCE((SELECT NULLIF(full_name, '') FROM users WHERE id = consent_requests.user_id), ''),
		        (SELECT count(DISTINCT scope) FROM consent_artifacts
		          WHERE request_id = consent_requests.id AND status = 'active'
		            AND (valid_to IS NULL OR valid_to > CURRENT_TIMESTAMP AT TIME ZONE 'UTC'))
		 FROM consent_requests WHERE user_id = $1 ORDER BY created_at DESC`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	return scanConsentRequests(rows)
}

// GetConsentRequestsByRequester retrieves consent requests by requester
func GetConsentRequestsByRequester(requesterID, requesterType string) ([]ConsentRequest, error) {
	db, err := getDB()
	if err != nil {
		return nil, err
	}

	rows, err := db.Query(context.Background(),
		`SELECT id, requester_id, requester_type, user_id, asset_keys, purposes, actions, COALESCE(attributes, 'null'::jsonb),
		        CASE WHEN status = 'pending' AND expires_at <= CURRENT_TIMESTAMP AT TIME ZONE 'UTC' THEN 'expired' ELSE status END,
		        COALESCE(request_message, ''), COALESCE(response_message, ''), expires_at, created_at, updated_at, approved_at, rejected_at,
		        COALESCE((SELECT name FROM organizations WHERE id = consent_requests.requester_id AND requester_type = 'organization'), ''),
		        COALESCE((SELECT NULLIF(full_name, '') FROM users WHERE id = consent_requests.user_id), ''),
		        (SELECT count(DISTINCT scope) FROM consent_artifacts
		          WHERE request_id = consent_requests.id AND status = 'active'
		            AND (valid_to IS NULL OR valid_to > CURRENT_TIMESTAMP AT TIME ZONE 'UTC'))
		 FROM consent_requests WHERE requester_id = $1 AND requester_type = $2 ORDER BY created_at DESC`,
		requesterID, requesterType)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	return scanConsentRequests(rows)
}

// GetConsentRequestByID retrieves a specific consent request
func GetConsentRequestByID(id string) (*ConsentRequest, error) {
	db, err := getDB()
	if err != nil {
		return nil, err
	}

	return scanSingleConsentRequest(db.QueryRow(context.Background(),
		`SELECT id, requester_id, requester_type, user_id, asset_keys, purposes, actions, COALESCE(attributes, 'null'::jsonb),
		        CASE WHEN status = 'pending' AND expires_at <= CURRENT_TIMESTAMP AT TIME ZONE 'UTC' THEN 'expired' ELSE status END,
		        COALESCE(request_message, ''), COALESCE(response_message, ''), expires_at, created_at, updated_at, approved_at, rejected_at,
		        COALESCE((SELECT name FROM organizations WHERE id = consent_requests.requester_id AND requester_type = 'organization'), ''),
		        COALESCE((SELECT NULLIF(full_name, '') FROM users WHERE id = consent_requests.user_id), ''),
		        (SELECT count(DISTINCT scope) FROM consent_artifacts
		          WHERE request_id = consent_requests.id AND status = 'active'
		            AND (valid_to IS NULL OR valid_to > CURRENT_TIMESTAMP AT TIME ZONE 'UTC'))
		 FROM consent_requests WHERE id = $1`, id))
}

var ErrRequestUnavailable = errors.New("request is no longer pending")
var ErrInvalidSelection = errors.New("select at least one requested data field")

func RespondToConsentRequest(ctx context.Context, id, userID, response string, approve bool, selected []string) (*ConsentRequest, error) {
	db, err := getDB()
	if err != nil {
		return nil, err
	}
	tx, err := db.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)
	req, err := scanSingleConsentRequest(tx.QueryRow(ctx,
		`SELECT id, requester_id, requester_type, user_id, asset_keys, purposes, actions, COALESCE(attributes, 'null'::jsonb),
		        status, COALESCE(request_message, ''), COALESCE(response_message, ''), expires_at, created_at, updated_at, approved_at, rejected_at,
		        COALESCE((SELECT name FROM organizations WHERE id = consent_requests.requester_id AND requester_type = 'organization'), ''),
		        COALESCE((SELECT NULLIF(full_name, '') FROM users WHERE id = consent_requests.user_id), ''),
		        (SELECT count(DISTINCT scope) FROM consent_artifacts
		          WHERE request_id = consent_requests.id AND status = 'active'
		            AND (valid_to IS NULL OR valid_to > CURRENT_TIMESTAMP AT TIME ZONE 'UTC'))
		 FROM consent_requests WHERE id = $1 AND user_id = $2 FOR UPDATE`, id, userID))
	if err != nil {
		return nil, err
	}
	now := time.Now().UTC()
	if req.Status != "pending" || (req.ExpiresAt != nil && !req.ExpiresAt.After(now)) {
		return nil, ErrRequestUnavailable
	}
	req.Status = "rejected"
	req.RejectedAt = &now
	if approve {
		if selected == nil {
			selected = req.AssetKeys
		}
		if len(selected) == 0 {
			return nil, ErrInvalidSelection
		}
		for _, field := range selected {
			if !slices.Contains(req.AssetKeys, field) {
				return nil, ErrInvalidSelection
			}
		}
		actions := make(map[string]bool, len(req.Actions))
		for _, action := range req.Actions {
			actions[action] = true
		}
		actionJSON, err := json.Marshal(actions)
		if err != nil {
			return nil, err
		}
		_, err = tx.Exec(ctx, `INSERT INTO consent_artifacts (user_id, scope, attributes, purpose, allowed_actions, valid_from, valid_to, status, request_id)
			SELECT $1, asset, jsonb_build_object('asset_key', asset), purpose, $2::jsonb, $3, $4, 'active', $5
			FROM (SELECT DISTINCT unnest($6::text[]) AS asset) assets
			CROSS JOIN (SELECT DISTINCT unnest($7::text[]) AS purpose) purposes`,
			req.UserID, string(actionJSON), now, req.ExpiresAt, req.ID, selected, req.Purposes)
		if err != nil {
			return nil, err
		}
		req.Status, req.ApprovedAt, req.RejectedAt = "approved", &now, nil
		req.ActiveFields = len(selected)
	}
	req.ResponseMessage, req.UpdatedAt = response, now
	_, err = tx.Exec(ctx, `UPDATE consent_requests SET status = $2, response_message = $3, updated_at = $4,
		approved_at = $5, rejected_at = $6 WHERE id = $1`, id, req.Status, response, now, req.ApprovedAt, req.RejectedAt)
	if err != nil {
		return nil, err
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	return req, nil
}

func GetPendingConsentRequests() ([]ConsentRequest, error) {
	db, err := getDB()
	if err != nil {
		return nil, err
	}
	rows, err := db.Query(context.Background(),
		`SELECT id, requester_id, requester_type, user_id, asset_keys, purposes, actions, COALESCE(attributes, 'null'::jsonb),
		        status, COALESCE(request_message, ''), COALESCE(response_message, ''), expires_at, created_at, updated_at, approved_at, rejected_at,
		        COALESCE((SELECT name FROM organizations WHERE id = consent_requests.requester_id AND requester_type = 'organization'), ''),
		        COALESCE((SELECT NULLIF(full_name, '') FROM users WHERE id = consent_requests.user_id), ''),
		        (SELECT count(DISTINCT scope) FROM consent_artifacts
		          WHERE request_id = consent_requests.id AND status = 'active'
		            AND (valid_to IS NULL OR valid_to > CURRENT_TIMESTAMP AT TIME ZONE 'UTC'))
		 FROM consent_requests WHERE status = 'pending' AND (expires_at IS NULL OR expires_at > CURRENT_TIMESTAMP AT TIME ZONE 'UTC')
		 ORDER BY created_at DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanConsentRequests(rows)
}

// ExpireConsentRequests marks expired requests as expired
func ExpireConsentRequests() error {
	db, err := getDB()
	if err != nil {
		return err
	}

	now := time.Now().UTC()

	_, err = db.Exec(context.Background(),
		`UPDATE consent_requests SET status = 'expired', updated_at = $1 
		 WHERE status = 'pending' AND expires_at < $1`, now)

	return err
}

// Helper functions
func scanConsentRequests(rows pgx.Rows) ([]ConsentRequest, error) {
	requests := []ConsentRequest{}
	for rows.Next() {
		request, err := scanSingleConsentRequest(rows)
		if err != nil {
			return nil, err
		}
		requests = append(requests, *request)
	}
	return requests, rows.Err()
}

func scanSingleConsentRequest(row interface{ Scan(...interface{}) error }) (*ConsentRequest, error) {
	var req ConsentRequest
	var assetKeysJSON, purposesJSON, actionsJSON, attributesJSON string

	err := row.Scan(&req.ID, &req.RequesterID, &req.RequesterType, &req.UserID,
		&assetKeysJSON, &purposesJSON, &actionsJSON, &attributesJSON,
		&req.Status, &req.RequestMessage, &req.ResponseMessage, &req.ExpiresAt,
		&req.CreatedAt, &req.UpdatedAt, &req.ApprovedAt, &req.RejectedAt, &req.RequesterName, &req.RecipientName, &req.ActiveFields)
	if err != nil {
		return nil, err
	}

	json.Unmarshal([]byte(assetKeysJSON), &req.AssetKeys)
	json.Unmarshal([]byte(purposesJSON), &req.Purposes)
	json.Unmarshal([]byte(actionsJSON), &req.Actions)
	json.Unmarshal([]byte(attributesJSON), &req.Attributes)

	return &req, nil
}

func stringPtr(s string) *string {
	return &s
}
