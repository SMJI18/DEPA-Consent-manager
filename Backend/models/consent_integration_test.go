package models

import (
	"context"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"os"
	"testing"
	"time"

	"github.com/google/uuid"
)

// Run against a disposable PostgreSQL database with TEST_DATABASE_URL set.
func TestCreateAndGetConsentIntegration(t *testing.T) {
	ctx, pool := testDatabase(t)

	// create a consent
	userID := uuid.NewString()
	// create a test user because consents.user_id references users(id)
	db := pool
	if _, err := db.Exec(ctx, `INSERT INTO users (id, email, user_type, password_hash, created_at) VALUES ($1,$2,$3,$4,$5)`, userID, userID+"@example.test", "test", "hash", time.Now().UTC()); err != nil {
		t.Fatalf("failed to insert test user: %v", err)
	}
	c := Consent{
		UserID:        userID,
		Region:        "US",
		Purposes:      []string{"analytics", "ads"},
		Vendors:       []string{"vendorA"},
		PolicyVersion: "1.0",
		TCString:      "test-tc",
		Status:        "granted",
		CreatedAt:     time.Now().UTC(),
		UpdatedAt:     time.Now().UTC(),
	}
	created, err := CreateConsent(c)
	if err != nil {
		t.Fatalf("CreateConsent failed: %v", err)
	}

	// ensure cleanup
	defer func() {
		db, _ := getDB()
		db.Exec(ctx, "DELETE FROM consents WHERE id=$1", created.ID)
		db.Exec(ctx, "DELETE FROM users WHERE id=$1", userID)
	}()

	// retrieve
	got, err := GetConsentsByUserID(userID)
	if err != nil {
		t.Fatalf("GetConsentsByUserID failed: %v", err)
	}
	if len(got) == 0 {
		t.Fatalf("expected at least one consent for user %s", userID)
	}
	if got[0].ID != created.ID {
		t.Fatalf("expected consent id %s, got %s", created.ID, got[0].ID)
	}
}

func testDatabase(t *testing.T) (context.Context, *pgxpool.Pool) {
	t.Helper()
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("TEST_DATABASE_URL is required for PostgreSQL integration tests")
	}
	ctx := context.Background()
	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	if err := pool.Ping(ctx); err != nil {
		t.Fatal(err)
	}
	InitDB(pool)
	return ctx, pool
}

func TestConsentRequestLifecycle(t *testing.T) {
	ctx, pool := testDatabase(t)
	organizationID, userID, differentOrgID := uuid.NewString(), uuid.NewString(), uuid.NewString()
	if _, err := pool.Exec(ctx, `INSERT INTO organizations (id, name, status) VALUES ($1, 'Workflow test', 'approved'), ($2, 'Other org', 'approved')`, organizationID, differentOrgID); err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, `INSERT INTO users (id, email, user_type, password_hash, status) VALUES ($1, $2, 'end_user', 'test', 'active')`, userID, userID+"@example.test"); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		pool.Exec(ctx, "DELETE FROM consent_artifacts WHERE user_id = $1", userID)
		pool.Exec(ctx, "DELETE FROM consent_requests WHERE user_id = $1", userID)
		pool.Exec(ctx, "DELETE FROM users WHERE id = $1", userID)
		pool.Exec(ctx, "DELETE FROM organizations WHERE id IN ($1, $2)", organizationID, differentOrgID)
	})
	request, err := CreateConsentRequest(ConsentRequest{RequesterID: organizationID, RequesterType: "organization", UserID: userID,
		AssetKeys: []string{"profile.name", "profile.email"}, Purposes: []string{"verification"}, Actions: []string{"read"}})
	if err != nil {
		t.Fatal(err)
	}
	requests, err := GetConsentRequestsByUser(userID)
	if err != nil || len(requests) != 1 || requests[0].Status != "pending" {
		t.Fatalf("pending list: %+v, %v", requests, err)
	}
	_, err = RespondToConsentRequest(ctx, request.ID, userID, "", true, []string{"profile.name"})
	if err != nil {
		t.Fatal(err)
	}
	_, err = RespondToConsentRequest(ctx, request.ID, userID, "", false, nil)
	if err != ErrRequestUnavailable {
		t.Fatalf("expected decision to be final, got %v", err)
	}

	for _, sample := range []struct {
		org, asset, action string
		allowed            bool
	}{
		{organizationID, "profile.name", "read", true},
		{organizationID, "profile.email", "read", false},
		{organizationID, "profile.name", "write", false},
		{differentOrgID, "profile.name", "read", false},
	} {
		grant, err := CheckConsentArtifact(sample.org, uuid.NewString(), userID, sample.asset, "verification", sample.action)
		if (grant != "") != sample.allowed || (err != nil && err != pgx.ErrNoRows) {
			t.Fatalf("grant %s for %+v: %v", grant, sample, err)
		}
		if sample.allowed {
			if err := RevokeConsentArtifact(grant, userID); err != nil {
				t.Fatal(err)
			}
		}
	}
	if _, err := CheckConsentArtifact(organizationID, uuid.NewString(), userID, "profile.name", "verification", "read"); err != pgx.ErrNoRows {
		t.Fatalf("expected revoked access to be denied, got %v", err)
	}
}

func TestAuditChainCoversTarget(t *testing.T) {
	ctx, pool := testDatabase(t)
	targetID, targetType := uuid.NewString(), "consent_request"
	entry, err := CreateAuditLog("test-audit", "integrity-check", &targetID, &targetType, map[string]interface{}{"status_code": 200})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		pool.Exec(ctx, "UPDATE audit_logs SET target_type = $2 WHERE id = $1", entry.ID, targetType)
	})
	if valid, err := VerifyAuditChain(); err != nil || !valid {
		t.Fatalf("expected valid chain, got %t with %v", valid, err)
	}
	if _, err := pool.Exec(ctx, "UPDATE audit_logs SET target_type = 'changed' WHERE id = $1", entry.ID); err != nil {
		t.Fatal(err)
	}
	if valid, err := VerifyAuditChain(); err != nil || valid {
		t.Fatalf("expected tampering to be detected, got %t with %v", valid, err)
	}
}
