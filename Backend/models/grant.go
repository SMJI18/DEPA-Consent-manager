package models

import (
	"context"
	"errors"
	"strconv"
	"time"

	"github.com/jackc/pgx/v5"
)

var ErrGrantTransition = errors.New("this change is unavailable for the current grant state")

type GrantDecision struct {
	Allowed   bool   `json:"allowed"`
	Reason    string `json:"reason"`
	ConsentID string `json:"consent_id,omitempty"`
}

func VerifyGrant(ctx context.Context, client *Client, userID, field, purpose, action, grantID string, actor AuditActor) (GrantDecision, error) {
	result := GrantDecision{Reason: "no_matching_grant"}
	db, err := getDB()
	if err != nil {
		return result, err
	}
	tx, err := db.Begin(ctx)
	if err != nil {
		return result, err
	}
	defer tx.Rollback(ctx)
	// Lock mutable authorization rows before taking the audit lock. Concurrent
	// writers either commit first and are observed or wait for this decision.
	var candidate string
	authQuery := activeGrantQuery + `
		AND (NULLIF($7,'') IS NULL OR ca.id = NULLIF($7,'')::uuid)
		AND EXISTS (SELECT 1 FROM api_clients sc WHERE sc.id = $2 AND sc.organization_id = $1
			AND sc.status = 'active' AND sc.secret_version = $8 AND 'verify_consent' = ANY(sc.scopes) FOR SHARE)
		ORDER BY ca.created_at DESC,ca.id DESC LIMIT 1 FOR SHARE OF ca,r,o,u`
	err = tx.QueryRow(ctx, authQuery, client.OrganizationID, client.ID, userID, field, purpose, action, grantID, client.SecretVersion).Scan(&candidate)
	if err == nil {
		if err = lockAuditChain(ctx, tx); err != nil {
			return result, err
		}
		// Time can advance while a row or the audit chain is contended.
		var valid bool
		err = tx.QueryRow(ctx, `SELECT valid_to IS NULL OR valid_to > clock_timestamp() AT TIME ZONE 'UTC'
			FROM consent_artifacts WHERE id = $1`, candidate).Scan(&valid)
		if err != nil {
			return result, err
		}
		if valid {
			result.Allowed, result.Reason, result.ConsentID = true, "matching_active_grant", candidate
		} else {
			result.Reason = "grant_expired"
		}
	} else if !errors.Is(err, pgx.ErrNoRows) {
		return result, err
	}
	decision := "denied"
	targetID, targetType := userID, "principal"
	auditReason := result.Reason
	if result.Allowed {
		decision, targetID, targetType = "allowed", result.ConsentID, "grant"
	} else if result.Reason == "no_matching_grant" {
		// Show the principal what happened to a matching permission without
		// revealing the reason to the external client.
		var status string
		err = tx.QueryRow(ctx, `SELECT `+grantAccessStatus+` FROM consent_artifacts ca`+grantOrganizations+`
			WHERE ca.user_id=$1 AND ca.scope=$2 AND ca.purpose=$3 AND ca.allowed_actions->>$4='true'
			AND (NULLIF($5,'') IS NULL OR ca.id=NULLIF($5,'')::uuid)
			AND ((r.requester_type='organization' AND r.requester_id=$6) OR (r.requester_type='client' AND r.requester_id=$7))
			ORDER BY ca.created_at DESC,ca.id DESC LIMIT 1`, userID, field, purpose, action, grantID, client.OrganizationID, client.ID).Scan(&status)
		if err != nil && !errors.Is(err, pgx.ErrNoRows) {
			return result, err
		}
		if status == "expired" || status == "revoked" || status == "suspended" || status == "unavailable" {
			auditReason = "grant_" + status
		}
	}
	err = actor.append(ctx, tx, "consent_verified", targetType, targetID, map[string]interface{}{
		"user_id": userID, "client_id": client.ClientID, "requested_grant_id": grantID,
		"asset_key": field, "purpose": purpose, "operation": action, "decision": decision, "reason": auditReason,
	})
	if err != nil {
		return GrantDecision{}, err
	}
	if err := tx.Commit(ctx); err != nil {
		return GrantDecision{}, err
	}
	return result, nil
}

type ConsentReceipt struct {
	RequestID    string                 `json:"request_id"`
	PrincipalID  string                 `json:"principal_id"`
	Organization string                 `json:"organization"`
	ApprovedAt   *time.Time             `json:"approved_at"`
	RequestedAt  time.Time              `json:"requested_at"`
	Grants       []ConsentArtifact      `json:"grants"`
	FieldDetails map[string]interface{} `json:"field_details,omitempty"`
}

func GetConsentReceipt(ctx context.Context, ID string, actor AuditActor) (*ConsentReceipt, error) {
	db, err := getDB()
	if err != nil {
		return nil, err
	}
	var receipt ConsentReceipt
	err = db.QueryRow(ctx, `SELECT r.id,r.user_id,COALESCE(o.name, ''),r.approved_at,r.created_at,r.attributes->'field_details'
		FROM consent_requests r LEFT JOIN organizations o ON o.id = r.requester_id AND r.requester_type = 'organization'
		WHERE r.id = $1 AND r.status = 'approved' AND (r.user_id = $2 OR
		($3 = 'institution_admin' AND r.requester_type = 'organization' AND r.requester_id = NULLIF($4,'')::uuid))`,
		ID, actor.ID, actor.Role, actor.OrganizationID).Scan(&receipt.RequestID, &receipt.PrincipalID, &receipt.Organization, &receipt.ApprovedAt, &receipt.RequestedAt, &receipt.FieldDetails)
	if err != nil {
		return nil, err
	}
	rows, err := db.Query(ctx, `SELECT ca.id,ca.scope,ca.purpose,ca.allowed_actions,ca.valid_from,ca.valid_to,
		`+grantAccessStatus+`, `+effectiveGrantStatus+`,
		ca.created_at FROM consent_artifacts ca`+grantOrganizations+
		`WHERE ca.request_id = $1 AND ca.user_id = $2 ORDER BY ca.scope,ca.purpose,ca.id`, ID, receipt.PrincipalID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	receipt.Grants = []ConsentArtifact{}
	for rows.Next() {
		var grant ConsentArtifact
		if err := rows.Scan(&grant.ID, &grant.Scope, &grant.Purpose, &grant.AllowedActions, &grant.ValidFrom, &grant.ValidTo, &grant.Status, &grant.LifecycleStatus, &grant.CreatedAt); err != nil {
			return nil, err
		}
		grant.UserID, grant.RequesterName = receipt.PrincipalID, receipt.Organization
		receipt.Grants = append(receipt.Grants, grant)
	}
	return &receipt, rows.Err()
}

func ChangeGrantState(ctx context.Context, id string, wholeRequest bool, operation string, actor AuditActor) (int, error) {
	db, err := getDB()
	if err != nil {
		return 0, err
	}
	tx, err := db.Begin(ctx)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback(ctx)
	state := map[string]string{"revoke": "revoked", "suspend": "suspended", "resume": "active"}[operation]
	if state == "" || (wholeRequest && operation != "revoke") {
		return 0, ErrGrantTransition
	}
	rows, err := tx.Query(ctx, `WITH owned AS MATERIALIZED (
		SELECT id FROM consent_artifacts WHERE user_id = $2 AND (($3 AND request_id = $1) OR (NOT $3 AND id = $1))
		ORDER BY id FOR UPDATE
		)
		UPDATE consent_artifacts a SET status = $4,state_changed_at = clock_timestamp(),version = version + 1
		FROM owned WHERE a.id = owned.id
		AND (valid_to IS NULL OR valid_to > clock_timestamp() AT TIME ZONE 'UTC')
		AND (($4 = 'revoked' AND status IN ('active','suspended')) OR
		(valid_from <= clock_timestamp() AT TIME ZONE 'UTC' AND
		(($4 = 'suspended' AND status = 'active') OR ($4 = 'active' AND status = 'suspended'))))
		RETURNING a.id,a.scope,a.purpose,a.version,a.request_id,
		(SELECT r.requester_id::text FROM consent_requests r WHERE r.id = a.request_id AND r.requester_type = 'organization')`,
		id, actor.ID, wholeRequest, state)
	if err != nil {
		return 0, err
	}
	type change struct {
		id, field, purpose string
		request, org       *string
		version            int
	}
	var changes []change
	for rows.Next() {
		var item change
		if err := rows.Scan(&item.id, &item.field, &item.purpose, &item.version, &item.request, &item.org); err != nil {
			rows.Close()
			return 0, err
		}
		changes = append(changes, item)
	}
	rows.Close()
	if err = rows.Err(); err != nil {
		return 0, err
	}
	if len(changes) == 0 {
		var exists bool
		err = tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM consent_artifacts WHERE user_id = $2
			AND (($3 AND request_id = $1) OR (NOT $3 AND id = $1)))`, id, actor.ID, wholeRequest).Scan(&exists)
		if err != nil {
			return 0, err
		}
		if exists {
			return 0, ErrGrantTransition
		}
		return 0, pgx.ErrNoRows
	}
	title := map[string]string{"revoke": "Access revoked", "suspend": "Access suspended", "resume": "Access resumed"}[operation]
	action := "grant_" + operation
	for _, item := range changes {
		details := map[string]interface{}{"user_id": actor.ID, "asset_key": item.field, "purpose": item.purpose, "state": state, "request_id": item.request, "reason": "recipient_requested"}
		if item.org != nil {
			details["organization_id"] = *item.org
		}
		if err = actor.append(ctx, tx, action, "grant", item.id, details); err != nil {
			return 0, err
		}
		if item.org != nil && item.request != nil {
			if err = notifyInstitution(ctx, tx, *item.org, action+":"+item.id+":"+strconv.Itoa(item.version), title, "View the request and its current grants.", "receipt", *item.request); err != nil {
				return 0, err
			}
		}
	}
	return len(changes), tx.Commit(ctx)
}
