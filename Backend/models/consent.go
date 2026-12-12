package models

import (
	"context"
	"encoding/json"
	"time"

	"github.com/google/uuid"
)

// Consent represents a user's consent record stored in the database.
// Purposes and Vendors are stored as JSON arrays to support flexible mappings.
type Consent struct {
	ID            string     `json:"id"`
	UserID        string     `json:"user_id"`
	Region        string     `json:"region"` // EU / US / IN / OTHER
	Purposes      []string   `json:"purposes"`
	Vendors       []string   `json:"vendors"`
	PolicyVersion string     `json:"policy_version"`
	TCString      string     `json:"tc_string"`
	Status        string     `json:"status"` // granted | revoked
	CreatedAt     time.Time  `json:"created_at"`
	UpdatedAt     time.Time  `json:"updated_at"`
	WithdrawnAt   *time.Time `json:"withdrawn_at,omitempty"`
}

// CreateConsent persists a new consent into the database.
func CreateConsent(c Consent) (*Consent, error) {
	return CreateAuditedConsent(context.Background(), c, AuditActor{Kind: "user", ID: c.UserID, Role: "end_user"})
}

func CreateAuditedConsent(ctx context.Context, c Consent, actor AuditActor) (*Consent, error) {
	db, err := getDB()
	if err != nil {
		return nil, err
	}

	c.ID = uuid.NewString()
	now := time.Now().UTC()
	c.CreatedAt = now
	c.UpdatedAt = now
	if c.Status == "" {
		c.Status = "granted"
	}

	purposesJSON, _ := json.Marshal(c.Purposes)
	vendorsJSON, _ := json.Marshal(c.Vendors)

	tx, err := db.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)
	_, err = tx.Exec(ctx,
		`INSERT INTO consents (id, user_id, region, purposes, vendors, policy_version, tc_string, status, created_at, updated_at)
         VALUES ($1,$2,$3,$4::jsonb,$5::jsonb,$6,$7,$8,$9,$10)`,
		c.ID, c.UserID, c.Region, string(purposesJSON), string(vendorsJSON), c.PolicyVersion, c.TCString, c.Status, c.CreatedAt, c.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	if err = actor.append(ctx, tx, "purpose_consent_created", "purpose_consent", c.ID, map[string]interface{}{
		"user_id": c.UserID, "purposes": c.Purposes, "vendors": c.Vendors,
	}); err != nil {
		return nil, err
	}
	return &c, tx.Commit(ctx)
}

// RevokeConsent marks an existing consent as revoked and sets withdrawn timestamp.
func RevokeConsent(ctx context.Context, id string, actor AuditActor) (*Consent, error) {
	db, err := getDB()
	if err != nil {
		return nil, err
	}
	now := time.Now().UTC()
	var consent Consent
	tx, err := db.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)
	err = tx.QueryRow(ctx, `UPDATE consents
		SET status = 'revoked', withdrawn_at = COALESCE(withdrawn_at, $1), updated_at = $1
		WHERE id = $2 AND user_id = $3 RETURNING id, user_id, status, withdrawn_at, updated_at`, now, id, actor.ID).
		Scan(&consent.ID, &consent.UserID, &consent.Status, &consent.WithdrawnAt, &consent.UpdatedAt)
	if err != nil {
		return nil, err
	}
	if err = actor.append(ctx, tx, "purpose_consent_revoked", "purpose_consent", id, map[string]interface{}{
		"user_id": actor.ID, "state": "revoked",
	}); err != nil {
		return nil, err
	}
	return &consent, tx.Commit(ctx)
}

// GetConsentsByUserID fetches consents for a user.
func GetConsentsByUserID(userID string) ([]Consent, error) {
	db, err := getDB()
	if err != nil {
		return nil, err
	}
	rows, err := db.Query(context.Background(), `SELECT id, user_id, region, purposes, vendors, policy_version, tc_string, status, created_at, updated_at, withdrawn_at FROM consents WHERE user_id=$1 ORDER BY created_at DESC`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := []Consent{}
	for rows.Next() {
		var c Consent
		var purposesData string
		var vendorsData string
		var withdrawnAt *time.Time
		if err := rows.Scan(&c.ID, &c.UserID, &c.Region, &purposesData, &vendorsData, &c.PolicyVersion, &c.TCString, &c.Status, &c.CreatedAt, &c.UpdatedAt, &withdrawnAt); err != nil {
			return nil, err
		}
		c.WithdrawnAt = withdrawnAt
		json.Unmarshal([]byte(purposesData), &c.Purposes)
		json.Unmarshal([]byte(vendorsData), &c.Vendors)
		out = append(out, c)
	}
	return out, rows.Err()
}
