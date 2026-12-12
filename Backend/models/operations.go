package models

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5"
)

type OperationEvent struct {
	Action       string    `json:"action"`
	Organization string    `json:"organization"`
	Decision     string    `json:"decision"`
	CreatedAt    time.Time `json:"created_at"`
}

type OperationSummary struct {
	PendingOrganizations int              `json:"pending_organizations"`
	Registered           int              `json:"registered_organizations"`
	ActiveClients        int              `json:"active_clients"`
	PendingRequests      int              `json:"pending_requests"`
	RecentDenials        int              `json:"recent_denials"`
	EmailFailures        int              `json:"email_failures"`
	Activity             []OperationEvent `json:"activity"`
}

func OperationsOverview(ctx context.Context) (OperationSummary, error) {
	var summary OperationSummary
	db, err := getDB()
	if err != nil {
		return summary, err
	}
	err = db.QueryRow(ctx, `SELECT
		(SELECT count(*) FROM organizations WHERE status='pending'),
		(SELECT count(*) FROM organizations WHERE status IN ('approved','suspended')),
		(SELECT count(*) FROM api_clients c JOIN organizations o ON o.id=c.organization_id WHERE c.status='active' AND o.status='approved'),
		(SELECT count(*) FROM consent_requests r WHERE `+effectiveRequestStatus+`='pending'),
		(SELECT count(*) FROM audit_logs WHERE action='consent_verified' AND details->>'decision'='denied'
			AND created_at>=(statement_timestamp() AT TIME ZONE 'UTC')-interval '7 days'),
		(SELECT count(*) FROM account_mail_jobs WHERE status='failed' AND created_at>=now()-interval '7 days')`).
		Scan(&summary.PendingOrganizations, &summary.Registered, &summary.ActiveClients, &summary.PendingRequests, &summary.RecentDenials, &summary.EmailFailures)
	if err != nil {
		return summary, err
	}
	rows, err := db.Query(ctx, `SELECT a.action,COALESCE(o.name,''),COALESCE(a.details->>'decision',''),a.created_at
		FROM audit_logs a LEFT JOIN organizations o ON o.id::text=a.details->>'organization_id'
		WHERE starts_with(a.action,'organization_') OR starts_with(a.action,'client_')
			OR starts_with(a.action,'consent_request_') OR (a.action='consent_verified' AND a.details->>'decision'='denied')
		ORDER BY a.created_at DESC,a.id DESC LIMIT 10`)
	if err != nil {
		return summary, err
	}
	summary.Activity, err = pgx.CollectRows(rows, pgx.RowToStructByPos[OperationEvent])
	return summary, err
}
