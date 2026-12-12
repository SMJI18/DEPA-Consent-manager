package models

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5"
)

type AuthorizationEvent struct {
	Organization string    `json:"organization"`
	Field        string    `json:"field"`
	Purpose      string    `json:"purpose"`
	Operation    string    `json:"operation"`
	Decision     string    `json:"decision"`
	Reason       string    `json:"reason"`
	CreatedAt    time.Time `json:"created_at"`
}

func AuthorizationHistory(ctx context.Context, userID string, limit, offset int) ([]AuthorizationEvent, error) {
	db, err := getDB()
	if err != nil {
		return nil, err
	}
	rows, err := db.Query(ctx, `SELECT COALESCE(o.name,''),COALESCE(a.details->>'asset_key',''),
		COALESCE(a.details->>'purpose',''),COALESCE(a.details->>'operation',''),
		COALESCE(a.details->>'decision',''),COALESCE(a.details->>'reason',''),a.created_at
		FROM audit_logs a LEFT JOIN organizations o ON o.id::text=a.details->>'organization_id'
		WHERE a.action='consent_verified' AND a.details->>'user_id'=$1
		ORDER BY a.created_at DESC,a.id DESC LIMIT NULLIF($2,0) OFFSET $3`, userID, limit, offset)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowToStructByPos[AuthorizationEvent])
}

type PrivacyGrant struct {
	ID             string          `json:"id"`
	RequestID      *string         `json:"request_id"`
	OrganizationID string          `json:"organization_id"`
	Organization   string          `json:"organization"`
	Field          string          `json:"field"`
	Label          string          `json:"label"`
	Purpose        string          `json:"purpose"`
	Actions        map[string]bool `json:"actions"`
	Status         string          `json:"status"`
	ValidTo        *time.Time      `json:"valid_to"`
	LastVerified   *time.Time      `json:"last_verified"`
}

func PrivacyGrants(ctx context.Context, userID string, limit, offset int) ([]PrivacyGrant, error) {
	db, err := getDB()
	if err != nil {
		return nil, err
	}
	rows, err := db.Query(ctx, `SELECT ca.id,ca.request_id,COALESCE(o.id::text,''),COALESCE(o.name,''),
		ca.scope,COALESCE(r.attributes->'field_details'->ca.scope->>'label', ''),ca.purpose,ca.allowed_actions,
		`+grantAccessStatus+`,
		ca.valid_to,(SELECT created_at FROM audit_logs a WHERE target_id=ca.id AND action='consent_verified'
		AND details->>'decision'='allowed' ORDER BY created_at DESC,id DESC LIMIT 1)
		FROM consent_artifacts ca`+grantOrganizations+`
		WHERE ca.user_id=$1 ORDER BY COALESCE(o.name,''),o.id,ca.scope,ca.created_at DESC,ca.id
		LIMIT NULLIF($2,0) OFFSET $3`, userID, limit, offset)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowToStructByPos[PrivacyGrant])
}

func RequestTimeline(ctx context.Context, requestID string) ([]AccountEvent, error) {
	db, err := getDB()
	if err != nil {
		return nil, err
	}
	rows, err := db.Query(ctx, `SELECT action,created_at FROM (
		SELECT id,action,created_at FROM audit_logs WHERE (target_id=$1 OR details->>'request_id'=$1::text)
			AND action IN ('consent_request_created','consent_renewal_requested','consent_request_approved',
				'consent_request_rejected','grant_suspend','grant_resume','grant_revoke')
		UNION ALL
		SELECT n.id,'recipient_notified',n.created_at FROM notifications n JOIN consent_requests owned ON owned.id=$1 AND owned.user_id=n.recipient_id
		WHERE n.deduplication_key IN ('consent_request_created:'||$1::text,'consent_renewal_requested:'||$1::text)
			AND n.type='in_app' AND n.recipient_type='user'
		UNION ALL
		SELECT r.id,'consent_request_expired',r.expires_at FROM consent_requests r
		WHERE r.id=$1 AND `+effectiveRequestStatus+`='expired' AND r.expires_at IS NOT NULL
		UNION ALL
		SELECT ca.id,'grant_expired',ca.valid_to FROM consent_artifacts ca
		WHERE ca.request_id=$1 AND `+effectiveGrantStatus+`='expired'
		UNION ALL
		SELECT r.id,'consent_renewal_requested',r.created_at FROM consent_requests r WHERE r.renewal_of=$1
	) events ORDER BY created_at DESC,id DESC,action LIMIT 100`, requestID)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowToStructByPos[AccountEvent])
}
