package models

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5"
)

func addInbox(ctx context.Context, tx pgx.Tx, userID, key, title, message, kind, id string) error {
	_, err := tx.Exec(ctx, `INSERT INTO notifications (type, recipient_id, recipient_type, title, message, data, status, deduplication_key)
		VALUES ('in_app', $1, 'user', $2, $3, jsonb_build_object('kind',$4::text,'id',$5::text), 'delivered', $6)
		ON CONFLICT (recipient_id, deduplication_key) DO NOTHING`, userID, title, message, kind, id, key)
	return err
}

func notifyInstitution(ctx context.Context, tx pgx.Tx, orgID, key, title, message, kind, id string) error {
	_, err := tx.Exec(ctx, `INSERT INTO notifications (type, recipient_id, recipient_type, title, message, data, status, deduplication_key)
		SELECT 'in_app', id, 'user', $2, $3, jsonb_build_object('kind',$4::text,'id',$5::text), 'delivered', $6
		FROM users WHERE organization_id = $1 AND user_type IN ('admin','institution_admin') AND status = 'active'
		ON CONFLICT (recipient_id, deduplication_key) DO NOTHING`, orgID, title, message, kind, id, key)
	return err
}

type InboxItem struct {
	ID        string     `json:"id"`
	Title     string     `json:"title"`
	Message   string     `json:"message"`
	Kind      string     `json:"kind"`
	TargetID  string     `json:"target_id"`
	Category  string     `json:"category"`
	ReadAt    *time.Time `json:"read_at"`
	CreatedAt time.Time  `json:"created_at"`
}

func GetInbox(ctx context.Context, userID string, offset int, filter string) ([]InboxItem, int, error) {
	db, err := getDB()
	if err != nil {
		return nil, 0, err
	}
	var unread int
	err = db.QueryRow(ctx, `SELECT count(*) FROM notifications WHERE recipient_id = $1 AND type = 'in_app'
		AND recipient_type = 'user' AND read_at IS NULL`, userID).Scan(&unread)
	if err != nil {
		return nil, 0, err
	}
	rows, err := db.Query(ctx, `SELECT id,title,message,COALESCE(data->>'kind',''),COALESCE(data->>'id',''),
		COALESCE(data->>'category', CASE WHEN starts_with(deduplication_key, 'grant_') OR starts_with(deduplication_key, 'account_') THEN 'security'
			WHEN starts_with(deduplication_key, 'consent_request_created:') THEN 'action' ELSE 'information' END),read_at,created_at
		FROM notifications WHERE recipient_id = $1 AND type = 'in_app' AND recipient_type = 'user'
		AND ($3='' OR ($3='unread' AND read_at IS NULL) OR ($3='read' AND read_at IS NOT NULL))
		ORDER BY created_at DESC,id DESC LIMIT 30 OFFSET $2`, userID, offset, filter)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	items := []InboxItem{}
	for rows.Next() {
		var item InboxItem
		if err := rows.Scan(&item.ID, &item.Title, &item.Message, &item.Kind, &item.TargetID, &item.Category, &item.ReadAt, &item.CreatedAt); err != nil {
			return nil, 0, err
		}
		items = append(items, item)
	}
	return items, unread, rows.Err()
}

func MarkInboxRead(ctx context.Context, userID string) error {
	db, err := getDB()
	if err != nil {
		return err
	}
	_, err = db.Exec(ctx, `UPDATE notifications SET read_at=now() AT TIME ZONE 'UTC',status='read'
		WHERE recipient_id=$1 AND recipient_type='user' AND type='in_app' AND read_at IS NULL`, userID)
	return err
}

func GenerateExpiryNotifications(ctx context.Context, reminderDays int) error {
	db, err := getDB()
	if err != nil {
		return err
	}
	_, err = db.Exec(ctx, `WITH cutoff AS (
		SELECT statement_timestamp() AT TIME ZONE 'UTC' AS now,
			statement_timestamp() AT TIME ZONE 'UTC' + make_interval(days=>$1) AS reminder
	), due_grants AS (
		SELECT ca.id,ca.user_id,ca.request_id,r.requester_id,ca.valid_to <= c.now AS expired
		FROM consent_artifacts ca CROSS JOIN cutoff c
		LEFT JOIN consent_requests r ON r.id=ca.request_id AND r.requester_type='organization'
		WHERE ca.status IN ('active','suspended') AND ca.valid_to <= c.reminder
	), due_requests AS (
		SELECT r.id,r.user_id,r.requester_id,r.requester_type,r.expires_at <= c.now AS expired
		FROM consent_requests r CROSS JOIN cutoff c
		WHERE r.status IN ('pending','expired') AND r.expires_at <= c.reminder
	), notices AS (
		SELECT g.user_id, COALESCE(g.request_id,g.id) AS target_id,
			CASE WHEN g.request_id IS NULL THEN 'grant' ELSE 'receipt' END AS kind,
			CASE WHEN g.expired THEN 'expired:' ELSE 'expiring:' END || g.id AS key,
			CASE WHEN g.expired THEN 'Access expired' ELSE 'Access expires soon' END AS title,
			'Review the field and its validity dates.' AS message,
			CASE WHEN g.expired THEN 'information' ELSE 'action' END AS category
		FROM due_grants g
		UNION ALL
		SELECT u.id,g.request_id,'receipt',(CASE WHEN g.expired THEN 'expired:' ELSE 'expiring:' END)||g.id,
			CASE WHEN g.expired THEN 'Access expired' ELSE 'Consent renewal may be needed' END,
			'Review the grant and request fresh consent if access is still needed.',
			CASE WHEN g.expired THEN 'information' ELSE 'action' END
		FROM due_grants g JOIN users u ON u.organization_id=g.requester_id
		WHERE u.status='active' AND u.user_type IN ('admin','institution_admin')
		UNION ALL
		SELECT recipient.id,r.id,'request',(CASE WHEN r.expired THEN 'request-expired:' ELSE 'request-deadline:' END)||r.id,
			CASE WHEN r.expired THEN 'Consent request expired' ELSE 'Consent review deadline approaching' END,
			'Open the request to view its decision deadline.',
			CASE WHEN r.expired THEN 'information' ELSE 'action' END
		FROM due_requests r JOIN LATERAL (
			SELECT r.user_id AS id UNION
			SELECT u.id FROM users u WHERE r.requester_type='organization' AND u.organization_id=r.requester_id
				AND u.status='active' AND u.user_type IN ('admin','institution_admin')
		) recipient ON true
	)
	INSERT INTO notifications(type,recipient_id,recipient_type,title,message,data,status,deduplication_key)
	SELECT 'in_app',n.user_id,'user',n.title,n.message,
		jsonb_build_object('kind',n.kind,'id',n.target_id,'category',n.category),'delivered',n.key
	FROM notices n WHERE NOT EXISTS (SELECT FROM notifications WHERE recipient_id=n.user_id AND deduplication_key=n.key)
	ORDER BY n.user_id,n.key LIMIT 500
	ON CONFLICT(recipient_id,deduplication_key) DO NOTHING`, reminderDays)
	return err
}

func SetInboxRead(ctx context.Context, userID, id string, read bool) error {
	db, err := getDB()
	if err != nil {
		return err
	}
	result, err := db.Exec(ctx, `UPDATE notifications SET read_at = CASE WHEN $3 THEN COALESCE(read_at, now() AT TIME ZONE 'UTC') END,
		status = CASE WHEN $3 THEN 'read' ELSE 'delivered' END
		WHERE recipient_id = $1 AND id = $2 AND type = 'in_app' AND recipient_type = 'user'`, userID, id, read)
	if err == nil && result.RowsAffected() == 0 {
		return pgx.ErrNoRows
	}
	return err
}
