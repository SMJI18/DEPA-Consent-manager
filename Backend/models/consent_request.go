package models

import (
	"context"
	"encoding/json"
	"errors"
	"slices"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

type ConsentRequest struct {
	ActiveFields    int                    `json:"active_fields"`
	RequesterName   string                 `json:"requester_name"`
	RecipientName   string                 `json:"recipient_name"`
	ID              string                 `json:"id"`
	RequesterID     string                 `json:"requester_id"`
	RequesterType   string                 `json:"requester_type"`
	UserID          string                 `json:"user_id"`
	AssetKeys       []string               `json:"asset_keys"`
	Purposes        []string               `json:"purposes"`
	Actions         []string               `json:"actions"`
	Attributes      map[string]interface{} `json:"attributes,omitempty"`
	Status          string                 `json:"status"`
	RequestMessage  string                 `json:"request_message"`
	ResponseMessage string                 `json:"response_message"`
	ExpiresAt       *time.Time             `json:"expires_at"`
	ValidityDays    *int                   `json:"validity_days"`
	RenewalOf       *string                `json:"renewal_of,omitempty"`
	CreatedAt       time.Time              `json:"created_at"`
	UpdatedAt       time.Time              `json:"updated_at"`
	ApprovedAt      *time.Time             `json:"approved_at"`
	RejectedAt      *time.Time             `json:"rejected_at"`
}

var (
	ErrRequestUnavailable      = errors.New("request is no longer pending")
	ErrInvalidSelection        = errors.New("select at least one requested data field")
	ErrDuplicateRequest        = errors.New("an identical request is already pending")
	ErrOrganizationUnavailable = errors.New("the requesting institution is unavailable")
)

const effectiveRequestStatus = `CASE WHEN r.status = 'pending' AND r.expires_at <= statement_timestamp() AT TIME ZONE 'UTC'
	THEN 'expired' ELSE r.status END`

const requestProjection = `SELECT r.id, r.requester_id, r.requester_type, r.user_id,
	r.asset_keys, r.purposes, r.actions, r.attributes,
	` + effectiveRequestStatus + `,
	COALESCE(r.request_message, ''), COALESCE(r.response_message, ''), r.expires_at,
	r.created_at, r.updated_at, r.approved_at, r.rejected_at, r.validity_days, r.renewal_of,
	COALESCE(o.name, ''), COALESCE(u.full_name, ''),
	(SELECT count(DISTINCT a.scope) FROM consent_artifacts a WHERE a.request_id = r.id AND a.status = 'active'
	 AND a.valid_from <= (now() AT TIME ZONE 'UTC') AND (a.valid_to IS NULL OR a.valid_to > (now() AT TIME ZONE 'UTC'))
	 AND (r.requester_type <> 'organization' OR o.status = 'approved'))
	FROM consent_requests r LEFT JOIN organizations o ON r.requester_type = 'organization' AND o.id = r.requester_id
	LEFT JOIN users u ON u.id = r.user_id`

func CreateConsentRequest(req ConsentRequest) (*ConsentRequest, error) {
	return CreateAuditedConsentRequest(context.Background(), req, AuditActor{ID: req.RequesterID,
		Kind: req.RequesterType, OrganizationID: req.RequesterID})
}

func CreateAuditedConsentRequest(ctx context.Context, req ConsentRequest, actor AuditActor) (*ConsentRequest, error) {
	db, err := getDB()
	if err != nil {
		return nil, err
	}
	tx, err := db.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)
	if err := lockRequestOrganization(ctx, tx, req); err != nil {
		return nil, err
	}
	if _, err = tx.Exec(ctx, `SELECT pg_advisory_xact_lock(hashtextextended($1, 71))`, req.RequesterID+":"+req.UserID); err != nil {
		return nil, err
	}
	req.ID, req.Status = uuid.NewString(), "pending"
	now := time.Now().UTC()
	req.CreatedAt, req.UpdatedAt = now, now
	if req.ExpiresAt == nil {
		deadline := now.AddDate(0, 0, 7)
		req.ExpiresAt = &deadline
	}
	for _, values := range [][]string{req.AssetKeys, req.Purposes, req.Actions} {
		slices.Sort(values)
	}
	req.AssetKeys, req.Purposes, req.Actions = slices.Compact(req.AssetKeys), slices.Compact(req.Purposes), slices.Compact(req.Actions)
	if req.RenewalOf != nil {
		var valid bool
		err = tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM consent_requests
			WHERE id = $1 AND requester_id = $2 AND requester_type = $3 AND user_id = $4 AND status = 'approved')`,
			req.RenewalOf, req.RequesterID, req.RequesterType, req.UserID).Scan(&valid)
		if err != nil {
			return nil, err
		}
		if !valid {
			return nil, pgx.ErrNoRows
		}
	}
	result, err := tx.Exec(ctx, `INSERT INTO consent_requests
		(id, requester_id, requester_type, user_id, asset_keys, purposes, actions, attributes,
		status, request_message, expires_at, created_at, updated_at, validity_days, renewal_of)
		SELECT $1, $2, $3, $4, $5::jsonb, $6::jsonb, $7::jsonb, $8::jsonb, 'pending', $9, $10, $11, $11, $12, $13
		WHERE NOT EXISTS (SELECT 1 FROM consent_requests WHERE requester_id = $2 AND requester_type = $3
		AND user_id = $4 AND status = 'pending' AND (expires_at IS NULL OR expires_at > $11)
		AND asset_keys @> $5::jsonb AND asset_keys <@ $5::jsonb AND purposes @> $6::jsonb AND purposes <@ $6::jsonb
		AND actions @> $7::jsonb AND actions <@ $7::jsonb)`,
		req.ID, req.RequesterID, req.RequesterType, req.UserID, req.AssetKeys, req.Purposes,
		req.Actions, req.Attributes, req.RequestMessage, req.ExpiresAt, now, req.ValidityDays, req.RenewalOf)
	if err != nil {
		return nil, err
	}
	if result.RowsAffected() == 0 {
		return nil, ErrDuplicateRequest
	}
	action, title := "consent_request_created", "New consent request"
	if req.RenewalOf != nil {
		action, title = "consent_renewal_requested", "Consent renewal requested"
	}
	if err := actor.append(ctx, tx, action, "consent_request", req.ID, requestAuditDetails(&req)); err != nil {
		return nil, err
	}
	if err := addInbox(ctx, tx, req.UserID, action+":"+req.ID, title, "Review the fields and purpose before deciding.", "request", req.ID); err != nil {
		return nil, err
	}
	return &req, tx.Commit(ctx)
}

func requestAuditDetails(req *ConsentRequest) map[string]interface{} {
	return map[string]interface{}{"user_id": req.UserID, "request_id": req.ID, "organization_id": req.RequesterID,
		"purposes": req.Purposes, "asset_keys": req.AssetKeys, "actions": req.Actions}
}

func GetConsentRequestsByUser(userID string) ([]ConsentRequest, error) {
	return listConsentRequests("WHERE r.user_id = $1", userID)
}

func GetConsentRequestsByRequester(requesterID, requesterType string) ([]ConsentRequest, error) {
	return listConsentRequests("WHERE r.requester_id = $1 AND r.requester_type = $2", requesterID, requesterType)
}

func GetPendingConsentRequests() ([]ConsentRequest, error) {
	return listConsentRequests("WHERE r.status = 'pending' AND (r.expires_at IS NULL OR r.expires_at > now() AT TIME ZONE 'UTC')")
}

func listConsentRequests(filter string, args ...interface{}) ([]ConsentRequest, error) {
	db, err := getDB()
	if err != nil {
		return nil, err
	}
	return queryConsentRequests(context.Background(), db, requestProjection+" "+filter+" ORDER BY r.created_at DESC, r.id DESC", args...)
}

type RequestCounts struct {
	Total    int `json:"total"`
	Pending  int `json:"pending"`
	Approved int `json:"approved"`
	Rejected int `json:"rejected"`
	Expired  int `json:"expired"`
}

func ConsentRequestPage(ctx context.Context, scope, id, status, search string, limit, offset int) ([]ConsentRequest, RequestCounts, error) {
	var counts RequestCounts
	db, err := getDB()
	if err != nil {
		return nil, counts, err
	}
	predicate := "r.user_id=$1"
	if scope == "institution" {
		predicate = "r.requester_type='organization' AND r.requester_id=$1"
	}
	tx, err := db.BeginTx(ctx, pgx.TxOptions{IsoLevel: pgx.RepeatableRead, AccessMode: pgx.ReadOnly})
	if err != nil {
		return nil, counts, err
	}
	defer tx.Rollback(ctx)
	err = tx.QueryRow(ctx, `SELECT count(*), count(*) FILTER (WHERE `+effectiveRequestStatus+`='pending'),
		count(*) FILTER (WHERE r.status='approved'),count(*) FILTER (WHERE r.status='rejected'),
		count(*) FILTER (WHERE `+effectiveRequestStatus+`='expired') FROM consent_requests r WHERE `+predicate, id).
		Scan(&counts.Total, &counts.Pending, &counts.Approved, &counts.Rejected, &counts.Expired)
	if err != nil {
		return nil, counts, err
	}
	requests, err := queryConsentRequests(ctx, tx, requestProjection+` WHERE `+predicate+
		` AND ($2='' OR `+effectiveRequestStatus+`=$2)
		AND ($3='' OR strpos(lower(concat_ws(' ',o.name,u.full_name,r.purposes::text,r.asset_keys::text)),lower($3))>0)
		ORDER BY r.created_at DESC,r.id DESC LIMIT $4 OFFSET $5`, id, status, search, limit, offset)
	if err != nil {
		return nil, counts, err
	}
	return requests, counts, tx.Commit(ctx)
}

func queryConsentRequests(ctx context.Context, db auditReader, query string, args ...interface{}) ([]ConsentRequest, error) {
	rows, err := db.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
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

func GetConsentRequestByID(ctx context.Context, id string) (*ConsentRequest, error) {
	db, err := getDB()
	if err != nil {
		return nil, err
	}
	return scanSingleConsentRequest(db.QueryRow(ctx, requestProjection+" WHERE r.id = $1", id))
}

func RespondToConsentRequest(ctx context.Context, id, userID, response string, approve bool, selected []string) (*ConsentRequest, error) {
	return RespondToAuditedConsentRequest(ctx, id, response, approve, selected, AuditActor{ID: userID, Kind: "user", Role: "end_user"})
}

func RespondToAuditedConsentRequest(ctx context.Context, id, response string, approve bool, selected []string, actor AuditActor) (*ConsentRequest, error) {
	db, err := getDB()
	if err != nil {
		return nil, err
	}
	tx, err := db.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)
	req, err := scanSingleConsentRequest(tx.QueryRow(ctx, requestProjection+" WHERE r.id = $1 AND r.user_id = $2 FOR UPDATE OF r", id, actor.ID))
	if err != nil {
		return nil, err
	}
	now := time.Now().UTC()
	if req.Status != "pending" || (req.ExpiresAt != nil && !req.ExpiresAt.After(now)) {
		return nil, ErrRequestUnavailable
	}
	req.Status, req.RejectedAt = "rejected", &now
	title := "Consent request rejected"
	details := requestAuditDetails(req)
	if approve {
		if err := lockRequestOrganization(ctx, tx, *req); err != nil {
			return nil, err
		}
		selected = slices.Clone(selected)
		slices.Sort(selected)
		selected = slices.Compact(selected)
		if len(selected) == 0 {
			return nil, ErrInvalidSelection
		}
		for _, field := range selected {
			if !slices.Contains(req.AssetKeys, field) {
				return nil, ErrInvalidSelection
			}
		}
		if req.RequesterType == "organization" {
			var registered int
			err = tx.QueryRow(ctx, `SELECT count(DISTINCT asset_key) FROM data_assets
				WHERE org_id = $1 AND asset_key = ANY($2)`, req.RequesterID, selected).Scan(&registered)
			if err != nil {
				return nil, err
			}
			if registered != len(selected) {
				return nil, ErrInvalidSelection
			}
		}
		actions := map[string]bool{}
		for _, action := range req.Actions {
			actions[action] = true
		}
		validTo := req.ExpiresAt
		if req.ValidityDays != nil {
			end := now.AddDate(0, 0, *req.ValidityDays)
			validTo = &end
		}
		_, err = tx.Exec(ctx, `INSERT INTO consent_artifacts (user_id, scope, attributes, purpose, allowed_actions, valid_from, valid_to, status, request_id)
			SELECT $1, asset, jsonb_build_object('asset_key', asset), purpose, $2::jsonb, $3, $4, 'active', $5
			FROM unnest($6::text[]) assets(asset) CROSS JOIN (SELECT DISTINCT unnest($7::text[]) AS purpose) purposes`,
			req.UserID, actions, now, validTo, req.ID, selected, req.Purposes)
		if err != nil {
			return nil, err
		}
		req.Status, req.ApprovedAt, req.RejectedAt = "approved", &now, nil
		req.ActiveFields = len(selected)
		title = "Consent request approved"
		if len(selected) < len(req.AssetKeys) {
			title = "Consent request partially approved"
		}
		details["approved_fields"] = selected
	}
	req.ResponseMessage, req.UpdatedAt = response, now
	_, err = tx.Exec(ctx, `UPDATE consent_requests SET status = $2, response_message = $3, updated_at = $4,
		approved_at = $5, rejected_at = $6 WHERE id = $1`, id, req.Status, response, now, req.ApprovedAt, req.RejectedAt)
	if err != nil {
		return nil, err
	}
	action := "consent_request_" + req.Status
	if err = actor.append(ctx, tx, action, "consent_request", id, details); err != nil {
		return nil, err
	}
	if req.RequesterType == "organization" {
		if err = notifyInstitution(ctx, tx, req.RequesterID, action+":"+id, title, "Open the request to review the decision.", "request", id); err != nil {
			return nil, err
		}
	}
	return req, tx.Commit(ctx)
}

func lockRequestOrganization(ctx context.Context, tx pgx.Tx, request ConsentRequest) error {
	if request.RequesterType != "organization" {
		return nil
	}
	var id string
	err := tx.QueryRow(ctx, `SELECT id FROM organizations WHERE id=$1 AND status='approved' FOR SHARE`,
		request.RequesterID).Scan(&id)
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrOrganizationUnavailable
	}
	return err
}

func ExpireConsentRequests() error {
	db, err := getDB()
	if err != nil {
		return err
	}
	_, err = db.Exec(context.Background(), `UPDATE consent_requests SET status = 'expired', updated_at = now() AT TIME ZONE 'UTC'
		WHERE status = 'pending' AND expires_at <= now() AT TIME ZONE 'UTC'`)
	return err
}

func scanSingleConsentRequest(row rowScanner) (*ConsentRequest, error) {
	var request ConsentRequest
	var fields, purposes, actions, attributes []byte
	err := row.Scan(&request.ID, &request.RequesterID, &request.RequesterType, &request.UserID, &fields, &purposes,
		&actions, &attributes, &request.Status, &request.RequestMessage, &request.ResponseMessage, &request.ExpiresAt,
		&request.CreatedAt, &request.UpdatedAt, &request.ApprovedAt, &request.RejectedAt, &request.ValidityDays,
		&request.RenewalOf, &request.RequesterName, &request.RecipientName, &request.ActiveFields)
	if err != nil {
		return nil, err
	}
	for _, value := range []struct {
		payload []byte
		target  interface{}
	}{
		{fields, &request.AssetKeys}, {purposes, &request.Purposes}, {actions, &request.Actions}, {attributes, &request.Attributes},
	} {
		if len(value.payload) != 0 {
			if err := json.Unmarshal(value.payload, value.target); err != nil {
				return nil, err
			}
		}
	}
	return &request, nil
}

func stringPtr(value string) *string { return &value }
