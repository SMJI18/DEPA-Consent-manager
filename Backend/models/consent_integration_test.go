package models

import (
	"context"
	"errors"
	"os"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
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
	if _, err := CreateAsset(Asset{OrgID: organizationID, AssetKey: "profile.name"}); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		pool.Exec(ctx, "DELETE FROM consent_artifacts WHERE user_id = $1", userID)
		pool.Exec(ctx, "DELETE FROM consent_requests WHERE user_id = $1", userID)
		pool.Exec(ctx, "DELETE FROM users WHERE id = $1", userID)
		pool.Exec(ctx, "DELETE FROM data_assets WHERE org_id = $1", organizationID)
		pool.Exec(ctx, "DELETE FROM api_clients WHERE organization_id = $1", organizationID)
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
	t.Run("audit insertion failure rolls back revocation and withholds verification", func(t *testing.T) {
		client, err := CreateClient(ctx, Client{
			ClientID: "fixture-" + uuid.NewString(), ClientSecretHash: "fixture",
			OrganizationID: organizationID, AllowedScopes: []string{"verify_consent"},
		}, AuditActor{Kind: "system"})
		if err != nil {
			t.Fatal(err)
		}
		verifyActor := AuditActor{ID: client.ClientID, Kind: "client", Role: "verify_consent", OrganizationID: organizationID}
		grant, err := VerifyGrant(ctx, client, userID, "profile.name", "verification", "read", "", verifyActor)
		if err != nil || !grant.Allowed || grant.ConsentID == "" {
			t.Fatalf("fixture should authorize a read: %+v, %v", grant, err)
		}
		_, err = pool.Exec(ctx, `ALTER TABLE audit_logs ADD CONSTRAINT fixture_fail_grant_audit
			CHECK (COALESCE(details->>'correlation_id', '') <> 'qa-audit-failure') NOT VALID`)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() {
			if _, err := pool.Exec(ctx, "ALTER TABLE audit_logs DROP CONSTRAINT fixture_fail_grant_audit"); err != nil {
				t.Errorf("remove audit fixture constraint: %v", err)
			}
		})
		revokeActor := AuditActor{ID: userID, Kind: "user", Role: "end_user", RequestID: "qa-audit-failure"}
		_, err = ChangeGrantState(ctx, grant.ConsentID, false, "revoke", revokeActor)
		requireAuditConstraintFailure(t, err)
		var state string
		if err := pool.QueryRow(ctx, "SELECT status FROM consent_artifacts WHERE id=$1", grant.ConsentID).Scan(&state); err != nil || state != "active" {
			t.Fatalf("revocation survived a rolled back audit write: status=%q error=%v", state, err)
		}
		verifyActor.RequestID = "qa-audit-failure"
		uncommitted, err := VerifyGrant(ctx, client, userID, "profile.name", "verification", "read", grant.ConsentID, verifyActor)
		requireAuditConstraintFailure(t, err)
		if uncommitted.Allowed || uncommitted.ConsentID != "" {
			t.Fatalf("verification returned an uncommitted authorization: %+v", uncommitted)
		}
	})

	for _, sample := range []struct {
		org, asset, action string
		allowed            bool
	}{
		{organizationID, "profile.email", "read", false},
		{organizationID, "profile.name", "write", false},
		{differentOrgID, "profile.name", "read", false},
		{organizationID, "profile.name", "read", true},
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

func requireAuditConstraintFailure(t *testing.T, err error) {
	t.Helper()
	var constraint *pgconn.PgError
	if !errors.As(err, &constraint) || constraint.ConstraintName != "fixture_fail_grant_audit" {
		t.Fatalf("expected the audit insert fixture to reject the operation, got %v", err)
	}
}

func TestCatalogFieldIdentityAndHistoricalSensitivity(t *testing.T) {
	ctx, pool := testDatabase(t)
	orgA, orgB := uuid.NewString(), uuid.NewString()
	if _, err := pool.Exec(ctx, "INSERT INTO organizations(id,name,status) VALUES ($1,'Catalog A','approved'),($2,'Catalog B','approved')", orgA, orgB); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		pool.Exec(ctx, "DELETE FROM data_assets WHERE org_id IN ($1,$2)", orgA, orgB)
		pool.Exec(ctx, "DELETE FROM organizations WHERE id IN ($1,$2)", orgA, orgB)
	})
	asset := Asset{OrgID: orgA, AssetKey: "fixture.grade", SensitivityLevel: 3}
	results := make(chan error, 2)
	var workers sync.WaitGroup
	for range 2 {
		workers.Go(func() {
			_, err := CreateAsset(asset)
			results <- err
		})
	}
	workers.Wait()
	close(results)
	accepted := 0
	for err := range results {
		if err == nil {
			accepted++
		} else if !errors.Is(err, ErrDuplicateAsset) {
			t.Fatal(err)
		}
	}
	if accepted != 1 {
		t.Fatalf("same organization/key accepted %d times, want 1", accepted)
	}
	asset.OrgID = orgB
	if _, err := CreateAsset(asset); err != nil {
		t.Fatalf("a different institution may independently register a field key: %v", err)
	}
	if _, err := pool.Exec(ctx, "INSERT INTO data_assets(org_id,asset_key,sensitivity_level) VALUES ($1,$2,1)", orgA, asset.AssetKey); err != nil {
		t.Fatal(err)
	}
	catalog, err := GetAssetsByOrg(orgA)
	if err != nil || len(catalog) != 1 || catalog[0].SensitivityLevel != 3 {
		t.Fatalf("legacy duplicates should retain the highest classification: %+v, %v", catalog, err)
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
