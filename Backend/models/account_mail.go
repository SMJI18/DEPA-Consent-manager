package models

import (
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
)

const (
	EmailVerification = "verify_email"
	PasswordRecovery  = "reset_password"
)

func accountCode(key, kind string, nonce []byte) string {
	mac := hmac.New(sha256.New, []byte(key))
	mac.Write([]byte("depa/account-mail/v1/" + kind + ":"))
	mac.Write(nonce)
	return base64.RawURLEncoding.EncodeToString(mac.Sum(nil))
}

func QueueAccountMail(ctx context.Context, email, kind, key string) error {
	db, err := getDB()
	if err != nil {
		return err
	}
	nonce := make([]byte, 32)
	if _, err := rand.Read(nonce); err != nil {
		return err
	}
	hash := sessionDigest(accountCode(key, kind, nonce))
	tx, err := db.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	// Pin the account before writing a token so reset and resend lock it first.
	var accountID string
	err = tx.QueryRow(ctx, `SELECT id FROM users WHERE lower(email)=lower($1) FOR KEY SHARE`, email).Scan(&accountID)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil
	}
	if err != nil {
		return err
	}
	var id string
	var expires time.Time
	switch kind {
	case EmailVerification:
		err = tx.QueryRow(ctx, `INSERT INTO email_verifications (user_id,token_hash,expires_at)
			SELECT id,$2,now()+interval '30 minutes' FROM users WHERE id=$1 AND email_verified_at IS NULL
			ON CONFLICT (user_id) DO UPDATE SET token_hash=EXCLUDED.token_hash,expires_at=EXCLUDED.expires_at,issued_at=now()
			WHERE email_verifications.issued_at <= now()-interval '1 minute' RETURNING user_id,expires_at`, accountID, hash).Scan(&id, &expires)
	case PasswordRecovery:
		err = tx.QueryRow(ctx, `INSERT INTO password_resets (user_id,token_hash,expires_at)
			SELECT id,$2,now()+interval '20 minutes' FROM users WHERE id=$1 AND status IN ('active','pending')
			ON CONFLICT (user_id) DO UPDATE SET token_hash=EXCLUDED.token_hash,expires_at=EXCLUDED.expires_at,issued_at=now()
			WHERE password_resets.issued_at <= now()-interval '1 minute' RETURNING user_id,expires_at`, accountID, hash).Scan(&id, &expires)
	default:
		return errors.New("unknown account mail kind")
	}
	if errors.Is(err, pgx.ErrNoRows) {
		return nil
	}
	if err != nil {
		return err
	}
	_, err = tx.Exec(ctx, `INSERT INTO account_mail_jobs (user_id, kind, nonce, expires_at) VALUES ($1,$2,$3,$4)`, id, kind, nonce, expires)
	if err != nil {
		return err
	}
	return tx.Commit(ctx)
}

func DispatchAccountMail(ctx context.Context, key string, deliver func(string, string, string) error) (bool, string, error) {
	db, err := getDB()
	if err != nil {
		return false, "", err
	}
	tx, err := db.Begin(ctx)
	if err != nil {
		return false, "", err
	}
	defer tx.Rollback(ctx)
	var id, email, kind string
	var nonce []byte
	var attempts int
	var expired bool
	err = tx.QueryRow(ctx, `SELECT j.id,u.email,j.kind,j.nonce,j.attempts,j.expires_at <= clock_timestamp()
		FROM account_mail_jobs j JOIN users u ON u.id=j.user_id
		WHERE j.status='pending' AND j.next_attempt_at <= now() ORDER BY j.next_attempt_at,j.id
		LIMIT 1 FOR UPDATE OF j SKIP LOCKED`).Scan(&id, &email, &kind, &nonce, &attempts, &expired)
	if errors.Is(err, pgx.ErrNoRows) {
		return false, "", nil
	}
	if err != nil {
		return false, "", err
	}
	code := accountCode(key, kind, nonce)
	var current bool
	err = tx.QueryRow(ctx, `SELECT EXISTS (
		SELECT 1 FROM email_verifications WHERE $2='verify_email' AND token_hash=$1 AND expires_at>now()
		UNION ALL SELECT 1 FROM password_resets WHERE $2='reset_password' AND token_hash=$1 AND expires_at>now()
	)`, sessionDigest(code), kind).Scan(&current)
	if err != nil {
		return false, "", err
	}
	state := "superseded"
	if expired {
		state = "failed"
	} else if current {
		attempts++
		state = "sent"
		if err := deliver(email, kind, code); err != nil {
			state = "pending"
			if attempts >= 4 {
				state = "failed"
			}
		}
	}
	_, err = tx.Exec(ctx, `UPDATE account_mail_jobs SET
		status=$2,attempts=$3,next_attempt_at=now()+make_interval(secs => $3*30),
		nonce=CASE WHEN $2='pending' THEN nonce END WHERE id=$1`, id, state, attempts)
	if err != nil {
		return false, "", err
	}
	return true, state, tx.Commit(ctx)
}
