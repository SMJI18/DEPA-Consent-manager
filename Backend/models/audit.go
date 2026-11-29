package models

import (
	"context"
	"depa-consent-backend/utils"
	"encoding/json"
	"errors"
	"github.com/jackc/pgx/v5"
	"strings"
	"time"

	"github.com/google/uuid"
)

type AuditLog struct {
	HashVersion   int                    `json:"-"`
	ID            string                 `json:"id"`
	Actor         string                 `json:"actor"`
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
	if _, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock(301227)`); err != nil {
		return nil, err
	}

	var previousHash *string
	var lastHash string
	var lastTime time.Time
	now := time.Now().UTC().Truncate(time.Microsecond)
	err = tx.QueryRow(ctx, `SELECT integrity_hash, created_at FROM audit_logs ORDER BY created_at DESC, id DESC LIMIT 1`).Scan(&lastHash, &lastTime)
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

	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	return &auditLog, nil
}

// GetAuditLogs retrieves audit logs with optional filtering
func GetAuditLogs(limit int, offset int, actor string, action string) ([]AuditLog, error) {
	db, err := getDB()
	if err != nil {
		return nil, err
	}

	query := `SELECT id, actor, action, target_id, target_type, details, previous_hash, integrity_hash, created_at 
			  FROM audit_logs WHERE 1=1`
	args := []interface{}{}
	argCount := 0

	if actor != "" {
		argCount++
		query += ` AND actor = $` + string(rune(argCount+'0'))
		args = append(args, actor)
	}

	if action != "" {
		argCount++
		query += ` AND action = $` + string(rune(argCount+'0'))
		args = append(args, action)
	}

	query += ` ORDER BY created_at DESC`

	if limit > 0 {
		argCount++
		query += ` LIMIT $` + string(rune(argCount+'0'))
		args = append(args, limit)
	}

	if offset > 0 {
		argCount++
		query += ` OFFSET $` + string(rune(argCount+'0'))
		args = append(args, offset)
	}

	rows, err := db.Query(context.Background(), query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var auditLogs []AuditLog
	for rows.Next() {
		var log AuditLog
		var detailsJSON string
		var previousHash *string

		err := rows.Scan(&log.ID, &log.Actor, &log.Action, &log.TargetID, &log.TargetType,
			&detailsJSON, &previousHash, &log.IntegrityHash, &log.CreatedAt)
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
	db, err := getDB()
	if err != nil {
		return false, err
	}

	rows, err := db.Query(context.Background(),
		`SELECT id, actor, action, target_id, target_type, COALESCE(details, 'null'::jsonb), previous_hash, integrity_hash, created_at, hash_version 
		 FROM audit_logs ORDER BY created_at ASC, id ASC`)
	if err != nil {
		return false, err
	}
	defer rows.Close()

	var previousHash string
	for rows.Next() {
		var log AuditLog
		var detailsJSON string
		err := rows.Scan(&log.ID, &log.Actor, &log.Action, &log.TargetID, &log.TargetType, &detailsJSON,
			&log.PreviousHash, &log.IntegrityHash, &log.CreatedAt, &log.HashVersion)
		if err != nil {
			return false, err
		}

		// Verify previous hash matches
		if (log.PreviousHash == nil && previousHash != "") || (log.PreviousHash != nil && *log.PreviousHash != previousHash) {
			return false, nil
		}

		expectedHash, err := auditHash(log, detailsJSON)
		if err != nil {
			return false, err
		}
		if expectedHash != log.IntegrityHash {
			return false, nil
		}

		previousHash = log.IntegrityHash
	}

	return rows.Err() == nil, rows.Err()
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
