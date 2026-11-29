package models

import (
	"context"
	"encoding/json"
	"time"

	"github.com/google/uuid"
)

type Webhook struct {
	ID             string     `json:"id"`
	OrganizationID string     `json:"organization_id"`
	URL            string     `json:"url"`
	EventTypes     []string   `json:"event_types"`
	Secret         string     `json:"-"`
	Status         string     `json:"status"` // active, inactive, failed
	RetryCount     int        `json:"retry_count"`
	LastTriggered  *time.Time `json:"last_triggered"`
	LastSuccess    *time.Time `json:"last_success"`
	LastError      *string    `json:"last_error"`
	CreatedAt      time.Time  `json:"created_at"`
	UpdatedAt      time.Time  `json:"updated_at"`
}

type WebhookDelivery struct {
	ID           string                 `json:"id"`
	WebhookID    string                 `json:"webhook_id"`
	EventID      string                 `json:"event_id"`
	EventType    string                 `json:"event_type"`
	Payload      map[string]interface{} `json:"payload"`
	Status       string                 `json:"status"` // pending, success, failed, retrying
	StatusCode   *int                   `json:"status_code"`
	Response     *string                `json:"response"`
	Error        *string                `json:"error"`
	AttemptCount int                    `json:"attempt_count"`
	NextRetry    *time.Time             `json:"next_retry"`
	CreatedAt    time.Time              `json:"created_at"`
	UpdatedAt    time.Time              `json:"updated_at"`
}

// CreateWebhook creates a new webhook
func CreateWebhook(w Webhook) (*Webhook, error) {
	db, err := getDB()
	if err != nil {
		return nil, err
	}

	w.ID = uuid.NewString()
	now := time.Now().UTC()
	w.CreatedAt = now
	w.UpdatedAt = now

	if w.Status == "" {
		w.Status = "active"
	}

	eventTypesJSON, _ := json.Marshal(w.EventTypes)

	_, err = db.Exec(context.Background(),
		`INSERT INTO webhooks (id, organization_id, url, event_types, secret, status, retry_count, created_at, updated_at)
		 VALUES ($1, $2, $3, $4::jsonb, $5, $6, $7, $8, $9)`,
		w.ID, w.OrganizationID, w.URL, string(eventTypesJSON), w.Secret, w.Status, w.RetryCount, w.CreatedAt, w.UpdatedAt)

	if err != nil {
		return nil, err
	}

	return &w, nil
}

// GetWebhooksByOrganization retrieves webhooks for an organization
func GetWebhooksByOrganization(orgID string) ([]Webhook, error) {
	db, err := getDB()
	if err != nil {
		return nil, err
	}

	rows, err := db.Query(context.Background(),
		`SELECT id, organization_id, url, event_types, secret, status, retry_count, 
		        last_triggered, last_success, last_error, created_at, updated_at
		 FROM webhooks WHERE organization_id = $1 ORDER BY created_at DESC`, orgID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var webhooks []Webhook
	for rows.Next() {
		var w Webhook
		var eventTypesJSON string

		err := rows.Scan(&w.ID, &w.OrganizationID, &w.URL, &eventTypesJSON, &w.Secret,
			&w.Status, &w.RetryCount, &w.LastTriggered, &w.LastSuccess, &w.LastError,
			&w.CreatedAt, &w.UpdatedAt)
		if err != nil {
			return nil, err
		}

		json.Unmarshal([]byte(eventTypesJSON), &w.EventTypes)
		webhooks = append(webhooks, w)
	}

	return webhooks, nil
}

// GetActiveWebhooks retrieves all active webhooks
func GetActiveWebhooks() ([]Webhook, error) {
	db, err := getDB()
	if err != nil {
		return nil, err
	}

	rows, err := db.Query(context.Background(),
		`SELECT id, organization_id, url, event_types, secret, status, retry_count, 
		        last_triggered, last_success, last_error, created_at, updated_at
		 FROM webhooks WHERE status = 'active' ORDER BY created_at DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var webhooks []Webhook
	for rows.Next() {
		var w Webhook
		var eventTypesJSON string

		err := rows.Scan(&w.ID, &w.OrganizationID, &w.URL, &eventTypesJSON, &w.Secret,
			&w.Status, &w.RetryCount, &w.LastTriggered, &w.LastSuccess, &w.LastError,
			&w.CreatedAt, &w.UpdatedAt)
		if err != nil {
			return nil, err
		}

		json.Unmarshal([]byte(eventTypesJSON), &w.EventTypes)
		webhooks = append(webhooks, w)
	}

	return webhooks, nil
}

// UpdateWebhookStatus updates webhook status and error information
func UpdateWebhookStatus(id, status string, lastError *string) error {
	db, err := getDB()
	if err != nil {
		return err
	}

	now := time.Now().UTC()

	if status == "active" {
		_, err = db.Exec(context.Background(),
			`UPDATE webhooks SET status = $1, last_success = $2, last_error = NULL, updated_at = $2 
			 WHERE id = $3`, status, now, id)
	} else {
		_, err = db.Exec(context.Background(),
			`UPDATE webhooks SET status = $1, last_error = $2, updated_at = $3 
			 WHERE id = $4`, status, lastError, now, id)
	}

	return err
}

// UpdateWebhookLastTriggered updates the last triggered timestamp
func UpdateWebhookLastTriggered(id string) error {
	db, err := getDB()
	if err != nil {
		return err
	}

	now := time.Now().UTC()
	_, err = db.Exec(context.Background(),
		`UPDATE webhooks SET last_triggered = $1, updated_at = $1 WHERE id = $2`, now, id)

	return err
}

// CreateWebhookDelivery creates a new webhook delivery record
func CreateWebhookDelivery(wd WebhookDelivery) (*WebhookDelivery, error) {
	db, err := getDB()
	if err != nil {
		return nil, err
	}

	wd.ID = uuid.NewString()
	now := time.Now().UTC()
	wd.CreatedAt = now
	wd.UpdatedAt = now

	if wd.Status == "" {
		wd.Status = "pending"
	}

	payloadJSON, _ := json.Marshal(wd.Payload)

	_, err = db.Exec(context.Background(),
		`INSERT INTO webhook_deliveries (id, webhook_id, event_id, event_type, payload, status, 
		                                status_code, response, error, attempt_count, next_retry, created_at, updated_at)
		 VALUES ($1, $2, $3, $4, $5::jsonb, $6, $7, $8, $9, $10, $11, $12, $13)`,
		wd.ID, wd.WebhookID, wd.EventID, wd.EventType, string(payloadJSON), wd.Status,
		wd.StatusCode, wd.Response, wd.Error, wd.AttemptCount, wd.NextRetry, wd.CreatedAt, wd.UpdatedAt)

	if err != nil {
		return nil, err
	}

	return &wd, nil
}

// UpdateWebhookDelivery updates a webhook delivery record
func UpdateWebhookDelivery(id, status string, statusCode *int, response, error *string, nextRetry *time.Time) error {
	db, err := getDB()
	if err != nil {
		return err
	}

	now := time.Now().UTC()

	_, err = db.Exec(context.Background(),
		`UPDATE webhook_deliveries 
		 SET status = $1, status_code = $2, response = $3, error = $4, next_retry = $5, 
		     attempt_count = attempt_count + 1, updated_at = $6
		 WHERE id = $7`,
		status, statusCode, response, error, nextRetry, now, id)

	return err
}

// GetPendingWebhookDeliveries retrieves deliveries that need to be retried
func GetPendingWebhookDeliveries() ([]WebhookDelivery, error) {
	db, err := getDB()
	if err != nil {
		return nil, err
	}

	now := time.Now().UTC()
	rows, err := db.Query(context.Background(),
		`SELECT id, webhook_id, event_id, event_type, payload, status, status_code, 
		        response, error, attempt_count, next_retry, created_at, updated_at
		 FROM webhook_deliveries 
		 WHERE status IN ('pending', 'retrying') 
		   AND (next_retry IS NULL OR next_retry <= $1)
		   AND attempt_count < 5
		 ORDER BY created_at ASC`, now)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var deliveries []WebhookDelivery
	for rows.Next() {
		var wd WebhookDelivery
		var payloadJSON string

		err := rows.Scan(&wd.ID, &wd.WebhookID, &wd.EventID, &wd.EventType, &payloadJSON,
			&wd.Status, &wd.StatusCode, &wd.Response, &wd.Error, &wd.AttemptCount,
			&wd.NextRetry, &wd.CreatedAt, &wd.UpdatedAt)
		if err != nil {
			return nil, err
		}

		json.Unmarshal([]byte(payloadJSON), &wd.Payload)
		deliveries = append(deliveries, wd)
	}

	return deliveries, nil
}

// DeleteWebhook deletes a webhook
func DeleteWebhook(id string) error {
	db, err := getDB()
	if err != nil {
		return err
	}

	_, err = db.Exec(context.Background(), `DELETE FROM webhooks WHERE id = $1`, id)
	return err
}
func ListWebhookDeliveries(ctx context.Context, webhookID string) ([]WebhookDelivery, error) {
	db, err := getDB()
	if err != nil {
		return nil, err
	}
	rows, err := db.Query(ctx, `SELECT id, webhook_id, event_id, event_type, payload, status, status_code,
		response, error, attempt_count, next_retry, created_at, updated_at
		FROM webhook_deliveries WHERE webhook_id = $1 ORDER BY created_at DESC LIMIT 100`, webhookID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	deliveries := []WebhookDelivery{}
	for rows.Next() {
		var item WebhookDelivery
		if err := rows.Scan(&item.ID, &item.WebhookID, &item.EventID, &item.EventType, &item.Payload, &item.Status,
			&item.StatusCode, &item.Response, &item.Error, &item.AttemptCount, &item.NextRetry, &item.CreatedAt, &item.UpdatedAt); err != nil {
			return nil, err
		}
		deliveries = append(deliveries, item)
	}
	return deliveries, rows.Err()
}

func ClaimWebhookDelivery(id string) (bool, error) {
	db, err := getDB()
	if err != nil {
		return false, err
	}
	now := time.Now().UTC()
	result, err := db.Exec(context.Background(), `UPDATE webhook_deliveries SET next_retry = $2
		WHERE id = $1 AND status IN ('pending', 'retrying') AND attempt_count < 5
		AND (next_retry IS NULL OR next_retry <= $3)`, id, now.Add(time.Minute), now)
	return err == nil && result.RowsAffected() == 1, err
}

func RequeueWebhookDelivery(ctx context.Context, id string) (bool, error) {
	db, err := getDB()
	if err != nil {
		return false, err
	}
	result, err := db.Exec(ctx, `UPDATE webhook_deliveries
		SET status = 'pending', attempt_count = 0, next_retry = NULL, updated_at = $2
		WHERE id = $1 AND status = 'failed'`, id, time.Now().UTC())
	return err == nil && result.RowsAffected() == 1, err
}

func QueueWebhookTest(ctx context.Context, id string) (*WebhookDelivery, error) {
	db, err := getDB()
	if err != nil {
		return nil, err
	}
	var destination string
	if err := db.QueryRow(ctx, `SELECT id FROM webhooks WHERE id = $1 AND status = 'active'`, id).Scan(&destination); err != nil {
		return nil, err
	}
	return CreateWebhookDelivery(WebhookDelivery{WebhookID: destination, EventID: uuid.NewString(), EventType: "webhook.test",
		Payload: map[string]interface{}{"type": "webhook.test"}, Status: "pending"})
}
