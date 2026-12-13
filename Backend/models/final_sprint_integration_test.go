package models

import (
	"context"
	"errors"
	"os"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

func TestPasswordResetExpiresAndRevokesSessions(t *testing.T) {
	ctx, pool := testDatabase(t)
	email := uuid.NewString() + "@example.test"
	user, err := CreateUser(User{Email: email, UserType: "end_user", Status: "active", PasswordHash: "old-fixture"})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_, _ = pool.Exec(ctx, "DELETE FROM notifications WHERE recipient_id=$1", user.ID)
		_, _ = pool.Exec(ctx, "DELETE FROM users WHERE id=$1", user.ID)
	})
	if _, err := pool.Exec(ctx, "UPDATE users SET email_verified_at=now() WHERE id=$1", user.ID); err != nil {
		t.Fatal(err)
	}
	session, err := CreateSession(ctx, user.ID)
	if err != nil {
		t.Fatal(err)
	}
	actor := AuditActor{ID: user.ID, Kind: "user", Role: "end_user"}
	key := "synthetic-disposable-mail-key"
	for iteration := 0; iteration < 2; iteration++ {
		if err := QueueAccountMail(ctx, email, PasswordRecovery, key); err != nil {
			t.Fatal(err)
		}
		if iteration == 0 {
			worked, state, err := DispatchAccountMail(ctx, key, func(string, string, string) error {
				return errors.New("synthetic transient mail failure")
			})
			if err != nil || !worked || state != "pending" {
				t.Fatalf("mail delivery wasn't scheduled for retry: %v %q %v", worked, state, err)
			}
			if _, err := pool.Exec(ctx, `UPDATE account_mail_jobs SET next_attempt_at=now()-interval '1 second'
				WHERE user_id=$1 AND status='pending'`, user.ID); err != nil {
				t.Fatal(err)
			}
		}
		var code string
		for attempt := 0; attempt < 20 && code == ""; attempt++ {
			worked, _, err := DispatchAccountMail(ctx, key, func(to, kind, token string) error {
				if to == email && kind == PasswordRecovery {
					code = token
				}
				return nil
			})
			if err != nil || !worked {
				t.Fatalf("mail dispatch: %v %v", worked, err)
			}
		}
		if code == "" {
			t.Fatal("recovery job did not dispatch")
		}
		if iteration == 0 {
			if _, err := pool.Exec(ctx, `UPDATE password_resets SET expires_at=now()-interval '1 minute',
				issued_at=now()-interval '2 minutes' WHERE user_id=$1`, user.ID); err != nil {
				t.Fatal(err)
			}
			if err := UpdateAccountPassword(ctx, actor, email, code, "", "new-fixture"); !errors.Is(err, ErrCredentialChanged) {
				t.Fatalf("expired reset code: %v", err)
			}
			continue
		}
		if err := UpdateAccountPassword(ctx, actor, email, code, "", "new-fixture"); err != nil {
			t.Fatal(err)
		}
		if err := UpdateAccountPassword(ctx, actor, email, code, "", "another-fixture"); !errors.Is(err, ErrCredentialChanged) {
			t.Fatalf("reused reset code: %v", err)
		}
	}
	if _, err := SessionUser(ctx, session); !errors.Is(err, pgx.ErrNoRows) {
		t.Fatalf("existing session was not revoked: %v", err)
	}
	if _, err := StartAuditedSession(ctx, actor, "old-fixture"); !errors.Is(err, ErrCredentialChanged) {
		t.Fatalf("stale credential created a session: %v", err)
	}
	if _, err := StartAuditedSession(ctx, actor, "new-fixture"); err != nil {
		t.Fatal(err)
	}
}

func TestOfflineExpiryNotificationsAndTransition(t *testing.T) {
	ctx, pool := testDatabase(t)
	user := uuid.NewString()
	if _, err := pool.Exec(ctx, `INSERT INTO users(id,email,user_type,password_hash,status) VALUES($1,$2,'end_user','fixture','active')`, user, user+"@example.test"); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_, _ = pool.Exec(ctx, "DELETE FROM notifications WHERE recipient_id=$1", user)
		_, _ = pool.Exec(ctx, "DELETE FROM consent_artifacts WHERE user_id=$1", user)
		_, _ = pool.Exec(ctx, "DELETE FROM consent_requests WHERE user_id=$1", user)
		_, _ = pool.Exec(ctx, "DELETE FROM users WHERE id=$1", user)
	})
	expired := time.Now().UTC().Add(-time.Hour)
	soon := time.Now().UTC().Add(time.Hour)
	grant, err := CreateConsentArtifact(ConsentArtifact{UserID: user, Scope: "fixture", Purpose: "fixture", Status: "suspended", ValidTo: &expired})
	if err != nil {
		t.Fatal(err)
	}
	for _, deadline := range []*time.Time{&expired, &soon} {
		if _, err := CreateConsentRequest(ConsentRequest{UserID: user, RequesterID: uuid.NewString(), RequesterType: "client",
			AssetKeys: []string{"fixture"}, Purposes: []string{"fixture"}, Actions: []string{"read"}, ExpiresAt: deadline}); err != nil {
			t.Fatal(err)
		}
	}
	results := make(chan error, 2)
	for range 2 {
		go func() { results <- GenerateExpiryNotifications(ctx, 7) }()
	}
	for range 2 {
		if err := <-results; err != nil {
			t.Fatal(err)
		}
	}
	var count int
	err = pool.QueryRow(ctx, `SELECT count(*) FROM notifications WHERE recipient_id=$1 AND
		(deduplication_key LIKE 'expired:%' OR deduplication_key LIKE 'request-expired:%'
		OR deduplication_key LIKE 'request-deadline:%')`, user).Scan(&count)
	if err != nil || count != 3 {
		t.Fatalf("worker produced %d reminders, expected three: %v", count, err)
	}
	for _, action := range []string{"resume", "revoke"} {
		if _, err := ChangeGrantState(ctx, grant.ID, false, action, AuditActor{ID: user, Kind: "user"}); !errors.Is(err, ErrGrantTransition) {
			t.Fatalf("expired grant changed by %q: %v", action, err)
		}
	}
	items, unread, err := GetInbox(ctx, user, 0, "unread")
	if err != nil || unread != 5 || len(items) != 5 {
		t.Fatalf("unexpected inbox count: %d %d %v", unread, len(items), err)
	}
	if err := MarkInboxRead(ctx, user); err != nil {
		t.Fatal(err)
	}
	items, unread, err = GetInbox(ctx, user, 0, "unread")
	if err != nil || unread != 0 || len(items) != 0 {
		t.Fatalf("unread notifications after mark all: %d %d %v", unread, len(items), err)
	}
}

func TestConcurrentGrantSuspensionHasOneTransition(t *testing.T) {
	ctx, pool := testDatabase(t)
	id := uuid.NewString()
	if _, err := pool.Exec(ctx, `INSERT INTO users(id,email,user_type,status,password_hash)
		VALUES($1,$2,'end_user','active','fixture')`, id, id+"@example.test"); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_, _ = pool.Exec(ctx, `DELETE FROM consent_artifacts WHERE user_id=$1`, id)
		_, _ = pool.Exec(ctx, `DELETE FROM users WHERE id=$1`, id)
	})
	expiry := time.Now().UTC().Add(time.Hour)
	grant, err := CreateConsentArtifact(ConsentArtifact{UserID: id, Scope: "field", Purpose: "test", ValidTo: &expiry})
	if err != nil {
		t.Fatal(err)
	}
	result := make(chan error, 2)
	for range 2 {
		go func() {
			_, err := ChangeGrantState(ctx, grant.ID, false, "suspend", AuditActor{ID: id, Kind: "user", Role: "end_user"})
			result <- err
		}()
	}
	var complete, conflict int
	for range 2 {
		err := <-result
		switch {
		case err == nil:
			complete++
		case errors.Is(err, ErrGrantTransition):
			conflict++
		default:
			t.Fatal(err)
		}
	}
	if complete != 1 || conflict != 1 {
		t.Fatalf("expected one suspension and one conflict, got %d and %d", complete, conflict)
	}
	var status string
	var version int
	if err := pool.QueryRow(ctx, `SELECT status,version FROM consent_artifacts WHERE id=$1`, grant.ID).Scan(&status, &version); err != nil || status != "suspended" || version != 2 {
		t.Fatalf("unexpected grant state: %q version %d: %v", status, version, err)
	}
}

func TestRestrictedRuntimeCannotModifyAudit(t *testing.T) {
	dsn := os.Getenv("TEST_RUNTIME_DATABASE_URL")
	if dsn == "" {
		t.Skip("TEST_RUNTIME_DATABASE_URL is required for runtime-role verification")
	}
	ctx := context.Background()
	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()
	if err := pool.Ping(ctx); err != nil {
		t.Fatal(err)
	}
	for _, statement := range []string{"UPDATE audit_logs SET action='fixture' WHERE false", "DELETE FROM audit_logs WHERE false", "TRUNCATE audit_logs", "CREATE TABLE public.unauthorized_fixture(id int)",
		"UPDATE users SET user_type='system_admin' WHERE false", "UPDATE consent_artifacts SET allowed_actions='{}' WHERE false"} {
		tx, err := pool.Begin(ctx)
		if err != nil {
			t.Fatal(err)
		}
		_, err = tx.Exec(ctx, statement)
		_ = tx.Rollback(ctx)
		var pgerr *pgconn.PgError
		if !errors.As(err, &pgerr) || pgerr.Code != "42501" {
			t.Fatalf("runtime operation %q was not rejected with insufficient privilege: %v", statement, err)
		}
	}
}
