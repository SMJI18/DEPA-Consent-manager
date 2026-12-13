package models

import (
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

func TestRevocableSessionAndVerification(t *testing.T) {
	ctx, pool := testDatabase(t)
	user, err := CreateUser(User{Email: uuid.NewString() + "@example.test", FullName: "Synthetic", Status: "active", UserType: "end_user", PasswordHash: "synthetic"})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _, _ = pool.Exec(ctx, "DELETE FROM users WHERE id=$1", user.ID) })
	secret, err := CreateSession(ctx, user.ID)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = SessionUser(ctx, secret); !errors.Is(err, pgx.ErrNoRows) {
		t.Fatal("unverified account was accepted")
	}
	code, err := IssueEmailVerification(ctx, user.ID)
	if err != nil {
		t.Fatal(err)
	}
	if ok, err := ConfirmEmail(ctx, uuid.NewString(), code); ok || err != nil {
		t.Fatalf("wrong owner: %v %v", ok, err)
	}
	if ok, err := ConfirmEmail(ctx, user.ID, code); !ok || err != nil {
		t.Fatalf("confirmation: %v %v", ok, err)
	}
	if ok, err := ConfirmEmail(ctx, user.ID, code); ok || err != nil {
		t.Fatalf("code replay: %v %v", ok, err)
	}
	if _, err = SessionUser(ctx, secret); err != nil {
		t.Fatal(err)
	}
	if _, err = pool.Exec(ctx, `UPDATE users SET status='suspended' WHERE id=$1`, user.ID); err != nil {
		t.Fatal(err)
	}
	if _, err = SessionUser(ctx, secret); !errors.Is(err, pgx.ErrNoRows) {
		t.Fatal("suspended account was accepted")
	}
	if _, err = pool.Exec(ctx, `UPDATE users SET status='active' WHERE id=$1`, user.ID); err != nil {
		t.Fatal(err)
	}
	secret, err = CreateSession(ctx, user.ID)
	if err != nil {
		t.Fatal(err)
	}
	if err = RevokeSession(ctx, secret); err != nil {
		t.Fatal(err)
	}
	if _, err = SessionUser(ctx, secret); !errors.Is(err, pgx.ErrNoRows) {
		t.Fatal("revoked session was accepted")
	}
}

func TestConsentAuditRollbackAndConcurrentApproval(t *testing.T) {
	ctx, pool := testDatabase(t)
	org, user := uuid.NewString(), uuid.NewString()
	if _, err := pool.Exec(ctx, `INSERT INTO organizations (id,name,status) VALUES ($1,'Test','approved')`, org); err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, `INSERT INTO users (id,email,user_type,status,password_hash) VALUES ($1,$2,'end_user','active','fixture')`, user, user+"@example.test"); err != nil {
		t.Fatal(err)
	}
	if _, err := CreateAsset(Asset{OrgID: org, AssetKey: "field"}); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_, _ = pool.Exec(ctx, "DELETE FROM notifications WHERE recipient_id=$1", user)
		_, _ = pool.Exec(ctx, "DELETE FROM consent_artifacts WHERE user_id=$1", user)
		_, _ = pool.Exec(ctx, "DELETE FROM consent_requests WHERE user_id=$1", user)
		_, _ = pool.Exec(ctx, "DELETE FROM users WHERE id=$1", user)
		_, _ = pool.Exec(ctx, "DELETE FROM data_assets WHERE org_id=$1", org)
		_, _ = pool.Exec(ctx, "DELETE FROM organizations WHERE id=$1", org)
	})
	request, err := CreateConsentRequest(ConsentRequest{RequesterID: org, RequesterType: "organization", UserID: user, AssetKeys: []string{"field"}, Purposes: []string{"purpose"}, Actions: []string{"read"}})
	if err != nil {
		t.Fatal(err)
	}
	for _, fields := range [][]string{nil, {}, {"other"}} {
		if _, err := RespondToConsentRequest(ctx, request.ID, user, "", true, fields); !errors.Is(err, ErrInvalidSelection) {
			t.Fatalf("expected explicit selection validation for %v, got %v", fields, err)
		}
	}
	if _, err := pool.Exec(ctx, `ALTER TABLE audit_logs ADD CONSTRAINT fixture_reject_approval CHECK(action <> 'consent_request_approved') NOT VALID`); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_, _ = pool.Exec(ctx, "ALTER TABLE audit_logs DROP CONSTRAINT IF EXISTS fixture_reject_approval")
	})
	if _, err := RespondToConsentRequest(ctx, request.ID, user, "", true, []string{"field"}); err == nil {
		t.Fatal("approval succeeded without audit")
	}
	row, err := GetConsentRequestByID(ctx, request.ID)
	if err != nil || row.Status != "pending" {
		t.Fatalf("request was not rolled back: %+v %v", row, err)
	}
	if _, err := pool.Exec(ctx, "ALTER TABLE audit_logs DROP CONSTRAINT fixture_reject_approval"); err != nil {
		t.Fatal(err)
	}
	errs := make(chan error, 2)
	var workers sync.WaitGroup
	for range 2 {
		workers.Add(1)
		go func() {
			defer workers.Done()
			_, err := RespondToConsentRequest(ctx, request.ID, user, "", true, []string{"field", "field"})
			errs <- err
		}()
	}
	workers.Wait()
	close(errs)
	passed, rejected := 0, 0
	for err := range errs {
		if err == nil {
			passed++
		} else if errors.Is(err, ErrRequestUnavailable) {
			rejected++
		} else {
			t.Fatal(err)
		}
	}
	if passed != 1 || rejected != 1 {
		t.Fatalf("unexpected concurrent decisions: %d %d", passed, rejected)
	}
	var grant string
	if err = pool.QueryRow(ctx, `UPDATE consent_artifacts SET valid_from = $2, valid_to = $3 WHERE request_id=$1 RETURNING id`,
		request.ID, time.Now().UTC().Add(-2*time.Hour), time.Now().UTC().Add(-time.Hour)).Scan(&grant); err != nil {
		t.Fatal(err)
	}
	if _, err = CheckConsentArtifact(org, uuid.NewString(), user, "field", "purpose", "read"); !errors.Is(err, pgx.ErrNoRows) {
		t.Fatalf("expired grant: %v", err)
	}
}

func TestConcurrentAuditLinksAndMissingMiddleRecord(t *testing.T) {
	ctx, pool := testDatabase(t)
	var workers sync.WaitGroup
	for range 12 {
		workers.Add(1)
		go func() {
			defer workers.Done()
			if _, err := CreateAuditLog("test:concurrent", "fixture", nil, nil, nil); err != nil {
				t.Error(err)
			}
		}()
	}
	workers.Wait()
	result, err := InspectAuditChain(ctx)
	if err != nil || !result.Valid || result.Verified < 12 {
		t.Fatalf("chain: %+v %v", result, err)
	}
	t.Setenv("AUDIT_CHECKPOINT_HASH", result.HeadHash)
	anchored, err := InspectAuditChain(ctx)
	if err != nil || !anchored.Valid || !anchored.CheckpointVerified {
		t.Fatalf("valid checkpoint not found: %+v %v", anchored, err)
	}
	// Keep the deletion and verification inside one rolled-back transaction.
	tx, err := pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback(ctx)
	if _, err = tx.Exec(ctx, `DELETE FROM audit_logs WHERE id = (SELECT id FROM audit_logs ORDER BY created_at DESC OFFSET 1 LIMIT 1)`); err != nil {
		t.Fatal(err)
	}
	result, err = inspectAuditChain(ctx, tx)
	if err != nil || result.Valid || result.InvalidRecord == "" {
		t.Fatalf("middle deletion not detected: %+v %v", result, err)
	}
	if err = tx.Rollback(ctx); err != nil {
		t.Fatal(err)
	}
	tail, err := pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer tail.Rollback(ctx)
	if _, err = tail.Exec(ctx, `DELETE FROM audit_logs WHERE integrity_hash=$1`, anchored.HeadHash); err != nil {
		t.Fatal(err)
	}
	result, err = inspectAuditChain(ctx, tail)
	if err != nil || result.Valid || result.CheckpointVerified || result.InvalidRecord != "" {
		t.Fatalf("anchored tail deletion not detected: %+v %v", result, err)
	}
}
