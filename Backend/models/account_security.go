package models

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

var ErrCredentialChanged = errors.New("credential or session is no longer valid")

type AccountSession struct {
	ID        string    `json:"id"`
	CreatedAt time.Time `json:"created_at"`
	ExpiresAt time.Time `json:"expires_at"`
	Current   bool      `json:"current"`
}

func StartAuditedSession(ctx context.Context, actor AuditActor, passwordHash string) (string, error) {
	db, err := getDB()
	if err != nil {
		return "", err
	}
	token, digest, err := newSessionSecret()
	if err != nil {
		return "", err
	}
	tx, err := db.Begin(ctx)
	if err != nil {
		return "", err
	}
	defer tx.Rollback(ctx)
	if actor.Role == "institution_admin" {
		var organization string
		err = tx.QueryRow(ctx, `SELECT id FROM organizations WHERE id=$1 AND status='approved' FOR SHARE`,
			actor.OrganizationID).Scan(&organization)
		if errors.Is(err, pgx.ErrNoRows) {
			return "", ErrCredentialChanged
		}
		if err != nil {
			return "", err
		}
	}
	result, err := tx.Exec(ctx, `INSERT INTO user_sessions (user_id,token_hash,expires_at)
		SELECT id,$2,now()+interval '8 hours' FROM users WHERE id=$1 AND password_hash=$3 AND status='active'
		AND email_verified_at IS NOT NULL FOR SHARE`, actor.ID, digest, passwordHash)
	if err != nil {
		return "", err
	}
	if result.RowsAffected() != 1 {
		return "", ErrCredentialChanged
	}
	if err := actor.append(ctx, tx, "account_signed_in", "account", actor.ID, nil); err != nil {
		return "", err
	}
	return token, tx.Commit(ctx)
}

func AccountSessions(ctx context.Context, userID, token string) ([]AccountSession, error) {
	db, err := getDB()
	if err != nil {
		return nil, err
	}
	rows, err := db.Query(ctx, `SELECT id,created_at,expires_at,token_hash=$2 FROM user_sessions
		WHERE user_id=$1 AND expires_at>now() ORDER BY created_at DESC,id DESC`, userID, sessionDigest(token))
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowToStructByPos[AccountSession])
}

func EndAccountSessions(ctx context.Context, actor AuditActor, sessionID, token string, all bool) error {
	db, err := getDB()
	if err != nil {
		return err
	}
	tx, err := db.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	if all {
		var account string
		if err := tx.QueryRow(ctx, `SELECT id FROM users WHERE id=$1 FOR UPDATE`, actor.ID).Scan(&account); err != nil {
			return err
		}
	}
	result, err := tx.Exec(ctx, `DELETE FROM user_sessions WHERE user_id=$1 AND (
		$2 OR (NULLIF($3,'') IS NULL AND token_hash=$4) OR (id=NULLIF($3,'')::uuid AND token_hash<>$4))`,
		actor.ID, all, sessionID, sessionDigest(token))
	if err != nil {
		return err
	}
	if result.RowsAffected() == 0 {
		return pgx.ErrNoRows
	}
	action := "account_session_revoked"
	if all {
		action = "account_sessions_revoked"
	}
	if err := actor.append(ctx, tx, action, "account", actor.ID, nil); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

func UpdateAccountPassword(ctx context.Context, actor AuditActor, email, resetCode, oldHash, newHash string) error {
	db, err := getDB()
	if err != nil {
		return err
	}
	tx, err := db.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	action := "account_password_changed"
	if resetCode != "" {
		var role string
		err = tx.QueryRow(ctx, `SELECT id,user_type FROM users WHERE lower(email)=lower($1)
			AND status IN ('active','pending') FOR UPDATE`, email).Scan(&actor.ID, &role)
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrCredentialChanged
		}
		if err != nil {
			return err
		}
		actor.Kind, actor.Role = "user", role
		result, err := tx.Exec(ctx, `DELETE FROM password_resets WHERE user_id=$1 AND token_hash=$2
			AND expires_at>clock_timestamp()`, actor.ID, sessionDigest(resetCode))
		if err != nil {
			return err
		}
		if result.RowsAffected() != 1 {
			return ErrCredentialChanged
		}
		action = "account_password_reset"
	}
	result, err := tx.Exec(ctx, `UPDATE users SET password_hash=$2,
		email_verified_at=CASE WHEN $3 THEN COALESCE(email_verified_at,now()) ELSE email_verified_at END
		WHERE id=$1 AND ($3 OR (status='active' AND password_hash=$4))`, actor.ID, newHash, resetCode != "", oldHash)
	if err != nil {
		return err
	}
	if result.RowsAffected() != 1 {
		return ErrCredentialChanged
	}
	for _, query := range []string{
		"DELETE FROM user_sessions WHERE user_id=$1",
		"DELETE FROM password_resets WHERE user_id=$1",
		"DELETE FROM email_verifications WHERE user_id=$1",
	} {
		if _, err := tx.Exec(ctx, query, actor.ID); err != nil {
			return err
		}
	}
	if err := actor.append(ctx, tx, action, "account", actor.ID, nil); err != nil {
		return err
	}
	if err := addInbox(ctx, tx, actor.ID, "account_security:"+uuid.NewString(), "Account password updated",
		"All sessions have been ended. Open Account security to review recent activity.", "account", actor.ID); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

type AccountEvent struct {
	Action    string    `json:"action"`
	CreatedAt time.Time `json:"created_at"`
}

func AccountSecurityActivity(ctx context.Context, userID string) ([]AccountEvent, error) {
	db, err := getDB()
	if err != nil {
		return nil, err
	}
	rows, err := db.Query(ctx, `SELECT action,created_at FROM audit_logs WHERE actor=$1
		AND starts_with(action,'account_') ORDER BY created_at DESC,id DESC LIMIT 30`, "user:"+userID)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowToStructByPos[AccountEvent])
}
