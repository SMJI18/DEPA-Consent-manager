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

	_, err = db.Exec(context.Background(),
		`INSERT INTO consents (id, user_id, region, purposes, vendors, policy_version, tc_string, status, created_at, updated_at)
         VALUES ($1,$2,$3,$4::jsonb,$5::jsonb,$6,$7,$8,$9,$10)`,
		c.ID, c.UserID, c.Region, string(purposesJSON), string(vendorsJSON), c.PolicyVersion, c.TCString, c.Status, c.CreatedAt, c.UpdatedAt,
	)
	if err != nil {
		return nil, err
	}
	return &c, nil
}

// RevokeConsent marks an existing consent as revoked and sets withdrawn timestamp.
func RevokeConsent(id, userID string) (*Consent, error) {
	db, err := getDB()
	if err != nil {
		return nil, err
	}
	now := time.Now().UTC()
	var consent Consent
	err = db.QueryRow(context.Background(), `UPDATE consents
		SET status = 'revoked', withdrawn_at = COALESCE(withdrawn_at, $1), updated_at = $1
		WHERE id = $2 AND user_id = $3 RETURNING id, user_id, status, withdrawn_at, updated_at`, now, id, userID).
		Scan(&consent.ID, &consent.UserID, &consent.Status, &consent.WithdrawnAt, &consent.UpdatedAt)
	return &consent, err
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
