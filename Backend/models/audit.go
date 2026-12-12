package models

import (
	"context"
	"depa-consent-backend/utils"
	"encoding/json"
	"errors"
	"github.com/jackc/pgx/v5"
	"maps"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
)

type AuditLog struct {
	HashVersion   int                    `json:"-"`
	ID            string                 `json:"id"`
	Actor         string                 `json:"actor"`
	ActorName     string                 `json:"actor_name,omitempty"`
	Action        string                 `json:"action"`
	TargetID      *string                `json:"target_id"`
	TargetType    *string                `json:"target_type"`
	Details       map[string]interface{} `json:"details"`
	PreviousHash  *string                `json:"previous_hash"`
	IntegrityHash string                 `json:"integrity_hash"`
	CreatedAt     time.Time              `json:"created_at"`
}

// CreateAuditLog creates a new audit log entry with tamper-evident hash chain
func CreateAuditLog(actor, action string, targetID, targetType *string, details map[string]interface{}) (*AuditLog, error) {
	db, err := getDB()
	if err != nil {
		return nil, err
	}

	ctx := context.Background()
	tx, err := db.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)
	entry, err := appendAudit(ctx, tx, actor, action, targetID, targetType, details)
	if err != nil {
		return nil, err
	}
	return entry, tx.Commit(ctx)
}

type AuditActor struct {
	ID, Kind, Role, OrganizationID, RequestID string
}

func (actor AuditActor) append(ctx context.Context, tx pgx.Tx, action string, targetType, targetID string, details map[string]interface{}) error {
	fields := map[string]interface{}{
		"actor_type": actor.Kind, "actor_role": actor.Role, "organization_id": actor.OrganizationID,
		"correlation_id": actor.RequestID, "outcome": "recorded",
	}
	maps.Copy(fields, details)
	_, err := appendAudit(ctx, tx, actor.Kind+":"+actor.ID, action, &targetID, &targetType, fields)
	return err
}

func appendAudit(ctx context.Context, tx pgx.Tx, actor, action string, targetID, targetType *string, details map[string]interface{}) (*AuditLog, error) {
	if err := lockAuditChain(ctx, tx); err != nil {
		return nil, err
	}

	var previousHash *string
	var lastHash string
	var lastTime time.Time
	now := time.Now().UTC().Truncate(time.Microsecond)
	err := tx.QueryRow(ctx, `SELECT integrity_hash, created_at FROM audit_logs ORDER BY created_at DESC, id DESC LIMIT 1`).Scan(&lastHash, &lastTime)
	switch {
	case err == nil:
		previousHash = &lastHash
		if !now.After(lastTime) {
			now = lastTime.Add(time.Microsecond)
		}
	case !errors.Is(err, pgx.ErrNoRows):
		return nil, err
	}

	// Create audit log entry
	auditLog := AuditLog{
		ID:           uuid.NewString(),
		Actor:        actor,
		Action:       action,
		TargetID:     targetID,
		TargetType:   targetType,
		Details:      details,
		PreviousHash: previousHash,
		CreatedAt:    now,
		HashVersion:  2,
	}

	detailsJSON, err := json.Marshal(auditLog.Details)
	if err != nil {
		return nil, err
	}
	var storedDetails string
	if err := tx.QueryRow(ctx, `SELECT $1::jsonb::text`, string(detailsJSON)).Scan(&storedDetails); err != nil {
		return nil, err
	}
	auditLog.IntegrityHash, err = auditHash(auditLog, storedDetails)
	if err != nil {
		return nil, err
	}
	_, err = tx.Exec(ctx,
		`INSERT INTO audit_logs (id, actor, action, target_id, target_type, details, previous_hash, integrity_hash, created_at, hash_version)
		 VALUES ($1, $2, $3, $4, $5, $6::jsonb, $7, $8, $9, $10)`,
		auditLog.ID, auditLog.Actor, auditLog.Action, auditLog.TargetID, auditLog.TargetType,
		string(detailsJSON), auditLog.PreviousHash, auditLog.IntegrityHash, auditLog.CreatedAt, auditLog.HashVersion)

	if err != nil {
		return nil, err
	}

	return &auditLog, nil
}

func lockAuditChain(ctx context.Context, tx pgx.Tx) error {
	_, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock(301227)`)
	return err
}

// GetAuditLogs retrieves audit logs with optional filtering
func GetAuditLogs(limit int, offset int, actor string, action string) ([]AuditLog, error) {
	return ListAuditLogs(context.Background(), limit, offset, actor, action, "", "")
}

func ListAuditLogs(ctx context.Context, limit, offset int, actor, action, organization, subject string) ([]AuditLog, error) {
	return ListAuditLogsBefore(ctx, limit, offset, actor, action, organization, subject, time.Time{}, "")
}

func ListAuditLogsBefore(ctx context.Context, limit, offset int, actor, action, organization, subject string, before time.Time, beforeID string) ([]AuditLog, error) {
	db, err := getDB()
	if err != nil {
		return nil, err
	}

	displayName := "''"
	if organization == "" && subject == "" {
		displayName = `COALESCE(CASE
			WHEN starts_with(actor,'user:') THEN (SELECT nullif(full_name,'') FROM users WHERE id::text=substring(audit_logs.actor from 6))
			WHEN starts_with(actor,'client:') THEN (SELECT nullif(name,'') FROM api_clients WHERE client_id=substring(audit_logs.actor from 8))
			WHEN starts_with(actor,'system:') THEN 'System'
		END,'')`
	}
	query := `SELECT id, actor, action, target_id, target_type, details, previous_hash, integrity_hash, created_at, ` + displayName +
		` FROM audit_logs WHERE 1=1`
	args := []interface{}{}
	argCount := 0

	if organization != "" {
		argCount++
		query += ` AND details->>'organization_id' = $` + strconv.Itoa(argCount)
		args = append(args, organization)
	}
	if subject != "" {
		argCount++
		query += ` AND (actor = 'user:' || $` + strconv.Itoa(argCount) + ` OR details->>'user_id' = $` + strconv.Itoa(argCount) + `)`
		args = append(args, subject)
	} else if actor != "" {
		argCount++
		query += ` AND actor = $` + strconv.Itoa(argCount)
		args = append(args, actor)
	}
	if action != "" {
		argCount++
		query += ` AND action = $` + strconv.Itoa(argCount)
		args = append(args, action)
	}

	if beforeID != "" {
		query += ` AND (created_at,id) < ($` + strconv.Itoa(argCount+1) + `,$` + strconv.Itoa(argCount+2) + `)`
		args = append(args, before, beforeID)
		argCount += 2
	}
	query += ` ORDER BY created_at DESC,id DESC`

	if limit > 0 {
		argCount++
		query += ` LIMIT $` + strconv.Itoa(argCount)
		args = append(args, limit)
	}

	if offset > 0 {
		argCount++
		query += ` OFFSET $` + strconv.Itoa(argCount)
		args = append(args, offset)
	}

	rows, err := db.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	auditLogs := []AuditLog{}
	for rows.Next() {
		var log AuditLog
		var detailsJSON string
		var previousHash *string

		err := rows.Scan(&log.ID, &log.Actor, &log.Action, &log.TargetID, &log.TargetType,
			&detailsJSON, &previousHash, &log.IntegrityHash, &log.CreatedAt, &log.ActorName)
		if err != nil {
			return nil, err
		}

		log.PreviousHash = previousHash
		json.Unmarshal([]byte(detailsJSON), &log.Details)
		delete(log.Details, "request_body")
		delete(log.Details, "response_body")
		auditLogs = append(auditLogs, log)
	}

	return auditLogs, rows.Err()
}

// VerifyAuditChain verifies the integrity of the audit log hash chain
func VerifyAuditChain() (bool, error) {
	result, err := InspectAuditChain(context.Background())
	return result.Valid, err
}

type AuditIntegrity struct {
	Valid              bool      `json:"chain_valid"`
	Verified           int       `json:"verified_records"`
	CheckedAt          time.Time `json:"checked_at"`
	InvalidRecord      string    `json:"invalid_record,omitempty"`
	Issue              string    `json:"issue,omitempty"`
	HeadHash           string    `json:"head_hash,omitempty"`
	CheckpointVerified bool      `json:"checkpoint_verified"`
}

func InspectAuditChain(ctx context.Context) (AuditIntegrity, error) {
	db, err := getDB()
	if err != nil {
		return AuditIntegrity{}, err
	}
	return inspectAuditChain(ctx, db)
}

type auditReader interface {
	Query(context.Context, string, ...interface{}) (pgx.Rows, error)
}

func inspectAuditChain(ctx context.Context, db auditReader) (AuditIntegrity, error) {
	result := AuditIntegrity{CheckedAt: time.Now().UTC()}

	rows, err := db.Query(ctx,
		`SELECT id, actor, action, target_id, target_type, COALESCE(details, 'null'::jsonb), previous_hash, integrity_hash, created_at, hash_version 
		 FROM audit_logs ORDER BY created_at ASC, id ASC`)
	if err != nil {
		return result, err
	}
	defer rows.Close()

	var previousHash string
	checkpoint := strings.TrimSpace(os.Getenv("AUDIT_CHECKPOINT_HASH"))
	for rows.Next() {
		var log AuditLog
		var detailsJSON string
		err := rows.Scan(&log.ID, &log.Actor, &log.Action, &log.TargetID, &log.TargetType, &detailsJSON,
			&log.PreviousHash, &log.IntegrityHash, &log.CreatedAt, &log.HashVersion)
		if err != nil {
			return result, err
		}

		// Verify previous hash matches
		if (log.PreviousHash == nil && previousHash != "") || (log.PreviousHash != nil && *log.PreviousHash != previousHash) {
			result.InvalidRecord, result.Issue = log.ID, "Previous hash is missing or does not match"
			return result, nil
		}

		expectedHash, err := auditHash(log, detailsJSON)
		if err != nil {
			return result, err
		}
		if expectedHash != log.IntegrityHash {
			result.InvalidRecord, result.Issue = log.ID, "Record content does not match its stored hash"
			return result, nil
		}

		previousHash = log.IntegrityHash
		result.Verified++
		if checkpoint != "" && checkpoint == previousHash {
			result.CheckpointVerified = true
		}
	}

	result.Valid = rows.Err() == nil
	if checkpoint != "" && !result.CheckpointVerified {
		result.Valid = false
		result.Issue = "The independently stored checkpoint is missing from this audit chain"
	}
	result.HeadHash = previousHash
	return result, rows.Err()
}

func auditHash(log AuditLog, detailsJSON string) (string, error) {
	var details map[string]interface{}
	decoder := json.NewDecoder(strings.NewReader(detailsJSON))
	decoder.UseNumber()
	if err := decoder.Decode(&details); err != nil {
		return "", err
	}
	previous := ""
	if log.PreviousHash != nil {
		previous = *log.PreviousHash
	}
	if log.HashVersion == 1 {
		canonical, err := json.Marshal(details)
		if err != nil {
			return "", err
		}
		return utils.ComputeHash(log.Actor+log.Action+string(canonical)+log.CreatedAt.UTC().Format(time.RFC3339), previous), nil
	}
	if log.HashVersion != 2 {
		return "", errors.New("unknown audit hash version")
	}
	framed, err := json.Marshal([]interface{}{log.HashVersion, log.ID, log.Actor, log.Action, log.TargetID,
		log.TargetType, details, log.CreatedAt.UTC().Format(time.RFC3339Nano)})
	if err != nil {
		return "", err
	}
	return utils.ComputeHash(string(framed), previous), nil
}
