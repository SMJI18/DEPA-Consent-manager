package models

import (
	"context"
	"encoding/json"
	"time"

	"github.com/google/uuid"
)

type ConsentEvent struct {
	ID         string                 `json:"id"`
	ConsentID  string                 `json:"consent_id"`
	UserID     string                 `json:"user_id"`
	EventType  string                 `json:"event_type"`
	ActorType  string                 `json:"actor_type"`
	ActorID    *string                `json:"actor_id"`
	Payload    map[string]interface{} `json:"payload"`
	OccurredAt time.Time              `json:"occurred_at"`
}

// CreateConsentEvent creates a new consent event
func CreateConsentEvent(event ConsentEvent) (*ConsentEvent, error) {
	db, err := getDB()
	if err != nil {
		return nil, err
	}

	event.ID = uuid.NewString()
	event.OccurredAt = time.Now().UTC()

	payloadJSON, _ := json.Marshal(event.Payload)

	_, err = db.Exec(context.Background(),
		`INSERT INTO consent_events (id, consent_id, user_id, event_type, actor_type, actor_id, payload, occurred_at)
		 VALUES ($1, NULLIF($2, '')::uuid, NULLIF($3, '')::uuid, $4, $5, $6, $7::jsonb, $8)`,
		event.ID, event.ConsentID, event.UserID, event.EventType, event.ActorType,
		event.ActorID, string(payloadJSON), event.OccurredAt)

	if err != nil {
		return nil, err
	}

	return &event, nil
}

// GetConsentEventsByConsentID retrieves events for a specific consent
func GetConsentEventsByConsentID(consentID string) ([]ConsentEvent, error) {
	db, err := getDB()
	if err != nil {
		return nil, err
	}

	rows, err := db.Query(context.Background(),
		`SELECT id, consent_id, user_id, event_type, actor_type, actor_id, payload, occurred_at
		 FROM consent_events WHERE consent_id = $1 ORDER BY occurred_at DESC`, consentID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var events []ConsentEvent
	for rows.Next() {
		var event ConsentEvent
		var payloadJSON string

		err := rows.Scan(&event.ID, &event.ConsentID, &event.UserID, &event.EventType,
			&event.ActorType, &event.ActorID, &payloadJSON, &event.OccurredAt)
		if err != nil {
			return nil, err
		}

		json.Unmarshal([]byte(payloadJSON), &event.Payload)
		events = append(events, event)
	}

	return events, nil
}

// GetConsentEventsByUserID retrieves events for a specific user
func GetConsentEventsByUserID(userID string) ([]ConsentEvent, error) {
	db, err := getDB()
	if err != nil {
		return nil, err
	}

	rows, err := db.Query(context.Background(),
		`SELECT id, consent_id, user_id, event_type, actor_type, actor_id, payload, occurred_at
		 FROM consent_events WHERE user_id = $1 ORDER BY occurred_at DESC`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var events []ConsentEvent
	for rows.Next() {
		var event ConsentEvent
		var payloadJSON string

		err := rows.Scan(&event.ID, &event.ConsentID, &event.UserID, &event.EventType,
			&event.ActorType, &event.ActorID, &payloadJSON, &event.OccurredAt)
		if err != nil {
			return nil, err
		}

		json.Unmarshal([]byte(payloadJSON), &event.Payload)
		events = append(events, event)
	}

	return events, nil
}
