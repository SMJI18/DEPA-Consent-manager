package models

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"

	"github.com/jackc/pgx/v5"
)

func newSessionSecret() (string, []byte, error) {
	secret := make([]byte, 32)
	if _, err := rand.Read(secret); err != nil {
		return "", nil, err
	}
	digest := sha256.Sum256(secret)
	return base64.RawURLEncoding.EncodeToString(secret), digest[:], nil
}

func sessionDigest(value string) []byte {
	decoded, err := base64.RawURLEncoding.Strict().DecodeString(value)
	if err != nil || len(decoded) != 32 {
		return nil
	}
	digest := sha256.Sum256(decoded)
	return digest[:]
}

func CreateSession(ctx context.Context, userID string) (string, error) {
	db, err := getDB()
	if err != nil {
		return "", err
	}
	secret, digest, err := newSessionSecret()
	if err != nil {
		return "", err
	}
	_, err = db.Exec(ctx, `INSERT INTO user_sessions (user_id, token_hash, expires_at) VALUES ($1, $2, now() + interval '8 hours')`, userID, digest)
	return secret, err
}

func SessionUser(ctx context.Context, secret string) (*User, error) {
	digest := sessionDigest(secret)
	if digest == nil {
		return nil, pgx.ErrNoRows
	}
	db, err := getDB()
	if err != nil {
		return nil, err
	}
	return scanUser(db.QueryRow(ctx, `SELECT u.id, u.email, COALESCE(u.phone, ''), COALESCE(u.full_name, ''),
		u.user_type, u.status, u.password_hash, COALESCE(u.organization_id::text, ''), u.created_at
		FROM user_sessions s JOIN users u ON u.id = s.user_id
		LEFT JOIN organizations o ON o.id = u.organization_id
		WHERE s.token_hash = $1 AND s.expires_at > now() AND u.status = 'active' AND u.email_verified_at IS NOT NULL
		AND (u.user_type IN ('end_user','system_admin') OR
		     (u.user_type IN ('admin','institution_admin') AND o.status = 'approved'))`, digest))
}

func RevokeSession(ctx context.Context, secret string) error {
	db, err := getDB()
	if err != nil {
		return err
	}
	_, err = db.Exec(ctx, `DELETE FROM user_sessions WHERE token_hash = $1`, sessionDigest(secret))
	return err
}

func AccountCanSignIn(ctx context.Context, userID string) (bool, error) {
	db, err := getDB()
	if err != nil {
		return false, err
	}
	var allowed bool
	err = db.QueryRow(ctx, `SELECT EXISTS (
		SELECT 1 FROM users u LEFT JOIN organizations o ON o.id = u.organization_id
		WHERE u.id = $1 AND u.status = 'active' AND u.email_verified_at IS NOT NULL
		AND (u.user_type IN ('end_user','system_admin') OR
		     (u.user_type IN ('admin','institution_admin') AND o.status = 'approved')))`, userID).Scan(&allowed)
	return allowed, err
}

func IssueEmailVerification(ctx context.Context, userID string) (string, error) {
	db, err := getDB()
	if err != nil {
		return "", err
	}
	secret, digest, err := newSessionSecret()
	if err != nil {
		return "", err
	}
	result, err := db.Exec(ctx, `INSERT INTO email_verifications (user_id, token_hash, expires_at)
		SELECT id, $2, now() + interval '30 minutes' FROM users WHERE id = $1 AND email_verified_at IS NULL
		ON CONFLICT (user_id) DO UPDATE SET token_hash = EXCLUDED.token_hash, expires_at = EXCLUDED.expires_at`, userID, digest)
	if err != nil || result.RowsAffected() == 0 {
		return "", err
	}
	return secret, nil
}

func ConfirmEmail(ctx context.Context, userID, secret string) (bool, error) {
	return ConfirmAccountEmail(ctx, AuditActor{ID: userID, Kind: "user"}, secret, "")
}

func ConfirmAccountEmail(ctx context.Context, actor AuditActor, secret, passwordHash string) (bool, error) {
	db, err := getDB()
	if err != nil {
		return false, err
	}
	tx, err := db.Begin(ctx)
	if err != nil {
		return false, err
	}
	defer tx.Rollback(ctx)
	result, err := tx.Exec(ctx, `UPDATE users SET email_verified_at=now() WHERE id=$1 AND email_verified_at IS NULL
		AND ($2='' OR password_hash=$2) AND EXISTS (SELECT 1 FROM email_verifications
			WHERE user_id=$1 AND token_hash=$3 AND expires_at>clock_timestamp())`,
		actor.ID, passwordHash, sessionDigest(secret))
	if err != nil || result.RowsAffected() == 0 {
		return false, err
	}
	result, err = tx.Exec(ctx, `DELETE FROM email_verifications WHERE user_id=$1 AND token_hash=$2
		AND expires_at>clock_timestamp()`, actor.ID, sessionDigest(secret))
	if err != nil || result.RowsAffected() == 0 {
		return false, err
	}
	if err := actor.append(ctx, tx, "account_email_verified", "account", actor.ID, nil); err != nil {
		return false, err
	}
	return true, tx.Commit(ctx)
}

func PurgeExpiredSessions(ctx context.Context) error {
	db, err := getDB()
	if err != nil {
		return err
	}
	_, err = db.Exec(ctx, `DELETE FROM user_sessions WHERE expires_at <= now();
		DELETE FROM email_verifications WHERE expires_at <= now();
		DELETE FROM password_resets WHERE expires_at <= now();
		DELETE FROM account_mail_jobs WHERE created_at <= now() - interval '30 days'`)
	return err
}
