package models

import (
	"context"
	"encoding/json"
	"time"

	"github.com/google/uuid"
)

// NotificationType represents different types of notifications
type NotificationType string

const (
	NotificationTypeEmail   NotificationType = "email"
	NotificationTypeSMS     NotificationType = "sms"
	NotificationTypePush    NotificationType = "push"
	NotificationTypeInApp   NotificationType = "in_app"
	NotificationTypeWebhook NotificationType = "webhook"
)

// NotificationPriority represents notification priority levels
type NotificationPriority string

const (
	NotificationPriorityLow      NotificationPriority = "low"
	NotificationPriorityMedium   NotificationPriority = "medium"
	NotificationPriorityHigh     NotificationPriority = "high"
	NotificationPriorityCritical NotificationPriority = "critical"
)

// NotificationStatus represents notification delivery status
type NotificationStatus string

const (
	NotificationStatusPending   NotificationStatus = "pending"
	NotificationStatusSent      NotificationStatus = "sent"
	NotificationStatusDelivered NotificationStatus = "delivered"
	NotificationStatusFailed    NotificationStatus = "failed"
	NotificationStatusRead      NotificationStatus = "read"
)

// Notification represents a notification to be sent
type Notification struct {
	ID            string                 `json:"id"`
	Type          NotificationType       `json:"type"`
	RecipientID   string                 `json:"recipient_id"`
	RecipientType string                 `json:"recipient_type"` // user, organization, admin
	Title         string                 `json:"title"`
	Message       string                 `json:"message"`
	Data          map[string]interface{} `json:"data"`
	Priority      NotificationPriority   `json:"priority"`
	Status        NotificationStatus     `json:"status"`
	Channel       string                 `json:"channel"` // email address, phone number, etc.
	TemplateID    *string                `json:"template_id"`
	ScheduledAt   *time.Time             `json:"scheduled_at"`
	SentAt        *time.Time             `json:"sent_at"`
	DeliveredAt   *time.Time             `json:"delivered_at"`
	ReadAt        *time.Time             `json:"read_at"`
	Error         *string                `json:"error"`
	RetryCount    int                    `json:"retry_count"`
	CreatedAt     time.Time              `json:"created_at"`
	UpdatedAt     time.Time              `json:"updated_at"`
}

// NotificationTemplate represents a reusable notification template
type NotificationTemplate struct {
	ID        string                 `json:"id"`
	Name      string                 `json:"name"`
	Type      NotificationType       `json:"type"`
	Subject   string                 `json:"subject"`
	Body      string                 `json:"body"`
	Variables []string               `json:"variables"`
	Settings  map[string]interface{} `json:"settings"`
	IsActive  bool                   `json:"is_active"`
	CreatedAt time.Time              `json:"created_at"`
	UpdatedAt time.Time              `json:"updated_at"`
}

// NotificationPreference represents user notification preferences
type NotificationPreference struct {
	ID               string                 `json:"id"`
	UserID           string                 `json:"user_id"`
	NotificationType NotificationType       `json:"notification_type"`
	EventTypes       []string               `json:"event_types"`
	Enabled          bool                   `json:"enabled"`
	Settings         map[string]interface{} `json:"settings"`
	CreatedAt        time.Time              `json:"created_at"`
	UpdatedAt        time.Time              `json:"updated_at"`
}

// CreateNotification creates a new notification
func CreateNotification(n Notification) (*Notification, error) {
	db, err := getDB()
	if err != nil {
		return nil, err
	}

	n.ID = uuid.NewString()
	now := time.Now().UTC()
	n.CreatedAt = now
	n.UpdatedAt = now

	if n.Status == "" {
		n.Status = NotificationStatusPending
	}

	if n.Priority == "" {
		n.Priority = NotificationPriorityMedium
	}

	dataJSON, _ := json.Marshal(n.Data)

	_, err = db.Exec(context.Background(),
		`INSERT INTO notifications (id, type, recipient_id, recipient_type, title, message,
		                           data, priority, status, channel, template_id, scheduled_at,
		                           retry_count, created_at, updated_at)
		 VALUES ($1, $2, $3, $4, $5, $6, $7::jsonb, $8, $9, $10, $11, $12, $13, $14, $15)`,
		n.ID, n.Type, n.RecipientID, n.RecipientType, n.Title, n.Message,
		string(dataJSON), n.Priority, n.Status, n.Channel, n.TemplateID, n.ScheduledAt,
		n.RetryCount, n.CreatedAt, n.UpdatedAt)

	if err != nil {
		return nil, err
	}

	return &n, nil
}

// UpdateNotificationStatus updates the status of a notification
func UpdateNotificationStatus(id string, status NotificationStatus, error *string) error {
	db, err := getDB()
	if err != nil {
		return err
	}

	now := time.Now().UTC()

	query := `UPDATE notifications SET status = $1, updated_at = $2`
	args := []interface{}{status, now}
	argCount := 2

	switch status {
	case NotificationStatusSent:
		argCount++
		query += `, sent_at = $` + string(rune(argCount+'0'))
		args = append(args, now)
	case NotificationStatusDelivered:
		argCount++
		query += `, delivered_at = $` + string(rune(argCount+'0'))
		args = append(args, now)
	case NotificationStatusRead:
		argCount++
		query += `, read_at = $` + string(rune(argCount+'0'))
		args = append(args, now)
	case NotificationStatusFailed:
		if error != nil {
			argCount++
			query += `, error = $` + string(rune(argCount+'0'))
			args = append(args, *error)
		}
		argCount++
		query += `, retry_count = retry_count + 1`
	}

	argCount++
	query += ` WHERE id = $` + string(rune(argCount+'0'))
	args = append(args, id)

	_, err = db.Exec(context.Background(), query, args...)
	return err
}

// GetNotificationsByRecipient retrieves notifications for a recipient
func GetNotificationsByRecipient(recipientID string, limit int) ([]Notification, error) {
	db, err := getDB()
	if err != nil {
		return nil, err
	}

	rows, err := db.Query(context.Background(),
		`SELECT id, type, recipient_id, recipient_type, title, message, data, priority,
		        status, channel, template_id, scheduled_at, sent_at, delivered_at, read_at,
		        error, retry_count, created_at, updated_at
		 FROM notifications WHERE recipient_id = $1 ORDER BY created_at DESC LIMIT $2`,
		recipientID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var notifications []Notification
	for rows.Next() {
		var n Notification
		var dataJSON string

		err := rows.Scan(&n.ID, &n.Type, &n.RecipientID, &n.RecipientType, &n.Title,
			&n.Message, &dataJSON, &n.Priority, &n.Status, &n.Channel, &n.TemplateID,
			&n.ScheduledAt, &n.SentAt, &n.DeliveredAt, &n.ReadAt, &n.Error,
			&n.RetryCount, &n.CreatedAt, &n.UpdatedAt)
		if err != nil {
			return nil, err
		}

		json.Unmarshal([]byte(dataJSON), &n.Data)
		notifications = append(notifications, n)
	}

	return notifications, nil
}

// GetPendingNotifications retrieves notifications that need to be sent
func GetPendingNotifications(limit int) ([]Notification, error) {
	db, err := getDB()
	if err != nil {
		return nil, err
	}

	now := time.Now().UTC()
	rows, err := db.Query(context.Background(),
		`SELECT id, type, recipient_id, recipient_type, title, message, data, priority,
		        status, channel, template_id, scheduled_at, sent_at, delivered_at, read_at,
		        error, retry_count, created_at, updated_at
		 FROM notifications 
		 WHERE status = 'pending' 
		   AND (scheduled_at IS NULL OR scheduled_at <= $1)
		   AND retry_count < 3
		 ORDER BY priority DESC, created_at ASC 
		 LIMIT $2`, now, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var notifications []Notification
	for rows.Next() {
		var n Notification
		var dataJSON string

		err := rows.Scan(&n.ID, &n.Type, &n.RecipientID, &n.RecipientType, &n.Title,
			&n.Message, &dataJSON, &n.Priority, &n.Status, &n.Channel, &n.TemplateID,
			&n.ScheduledAt, &n.SentAt, &n.DeliveredAt, &n.ReadAt, &n.Error,
			&n.RetryCount, &n.CreatedAt, &n.UpdatedAt)
		if err != nil {
			return nil, err
		}

		json.Unmarshal([]byte(dataJSON), &n.Data)
		notifications = append(notifications, n)
	}

	return notifications, nil
}

// CreateNotificationTemplate creates a new notification template
func CreateNotificationTemplate(nt NotificationTemplate) (*NotificationTemplate, error) {
	db, err := getDB()
	if err != nil {
		return nil, err
	}

	nt.ID = uuid.NewString()
	now := time.Now().UTC()
	nt.CreatedAt = now
	nt.UpdatedAt = now

	variablesJSON, _ := json.Marshal(nt.Variables)
	settingsJSON, _ := json.Marshal(nt.Settings)

	_, err = db.Exec(context.Background(),
		`INSERT INTO notification_templates (id, name, type, subject, body, variables,
		                                    settings, is_active, created_at, updated_at)
		 VALUES ($1, $2, $3, $4, $5, $6::jsonb, $7::jsonb, $8, $9, $10)`,
		nt.ID, nt.Name, nt.Type, nt.Subject, nt.Body, string(variablesJSON),
		string(settingsJSON), nt.IsActive, nt.CreatedAt, nt.UpdatedAt)

	if err != nil {
		return nil, err
	}

	return &nt, nil
}

// GetNotificationTemplate retrieves a notification template by ID
func GetNotificationTemplate(id string) (*NotificationTemplate, error) {
	db, err := getDB()
	if err != nil {
		return nil, err
	}

	var nt NotificationTemplate
	var variablesJSON, settingsJSON string

	err = db.QueryRow(context.Background(),
		`SELECT id, name, type, subject, body, variables, settings, is_active, created_at, updated_at
		 FROM notification_templates WHERE id = $1`, id).Scan(
		&nt.ID, &nt.Name, &nt.Type, &nt.Subject, &nt.Body, &variablesJSON,
		&settingsJSON, &nt.IsActive, &nt.CreatedAt, &nt.UpdatedAt)

	if err != nil {
		return nil, err
	}

	json.Unmarshal([]byte(variablesJSON), &nt.Variables)
	json.Unmarshal([]byte(settingsJSON), &nt.Settings)

	return &nt, nil
}

// CreateNotificationPreference creates or updates a notification preference
func CreateNotificationPreference(np NotificationPreference) (*NotificationPreference, error) {
	db, err := getDB()
	if err != nil {
		return nil, err
	}

	np.ID = uuid.NewString()
	now := time.Now().UTC()
	np.CreatedAt = now
	np.UpdatedAt = now

	eventTypesJSON, _ := json.Marshal(np.EventTypes)
	settingsJSON, _ := json.Marshal(np.Settings)

	_, err = db.Exec(context.Background(),
		`INSERT INTO notification_preferences (id, user_id, notification_type, event_types,
		                                      enabled, settings, created_at, updated_at)
		 VALUES ($1, $2, $3, $4::jsonb, $5, $6::jsonb, $7, $8)
		 ON CONFLICT (user_id, notification_type) 
		 DO UPDATE SET event_types = $4::jsonb, enabled = $5, settings = $6::jsonb, updated_at = $8`,
		np.ID, np.UserID, np.NotificationType, string(eventTypesJSON),
		np.Enabled, string(settingsJSON), np.CreatedAt, np.UpdatedAt)

	if err != nil {
		return nil, err
	}

	return &np, nil
}

// GetNotificationPreferences retrieves notification preferences for a user
func GetNotificationPreferences(userID string) ([]NotificationPreference, error) {
	db, err := getDB()
	if err != nil {
		return nil, err
	}

	rows, err := db.Query(context.Background(),
		`SELECT id, user_id, notification_type, event_types, enabled, settings, created_at, updated_at
		 FROM notification_preferences WHERE user_id = $1`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var preferences []NotificationPreference
	for rows.Next() {
		var np NotificationPreference
		var eventTypesJSON, settingsJSON string

		err := rows.Scan(&np.ID, &np.UserID, &np.NotificationType, &eventTypesJSON,
			&np.Enabled, &settingsJSON, &np.CreatedAt, &np.UpdatedAt)
		if err != nil {
			return nil, err
		}

		json.Unmarshal([]byte(eventTypesJSON), &np.EventTypes)
		json.Unmarshal([]byte(settingsJSON), &np.Settings)

		preferences = append(preferences, np)
	}

	return preferences, nil
}

// MarkNotificationAsRead marks a notification as read
func MarkNotificationAsRead(id string) error {
	return UpdateNotificationStatus(id, NotificationStatusRead, nil)
}
func ListNotificationTemplates(ctx context.Context) ([]NotificationTemplate, error) {
	db, err := getDB()
	if err != nil {
		return nil, err
	}
	rows, err := db.Query(ctx, `SELECT id, name, type, COALESCE(subject, ''), body, variables, settings,
		is_active, created_at, updated_at FROM notification_templates ORDER BY created_at DESC LIMIT 100`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	templates := []NotificationTemplate{}
	for rows.Next() {
		var item NotificationTemplate
		if err := rows.Scan(&item.ID, &item.Name, &item.Type, &item.Subject, &item.Body, &item.Variables, &item.Settings,
			&item.IsActive, &item.CreatedAt, &item.UpdatedAt); err != nil {
			return nil, err
		}
		templates = append(templates, item)
	}
	return templates, rows.Err()
}

func NotificationStats(ctx context.Context) (map[string]int, error) {
	db, err := getDB()
	if err != nil {
		return nil, err
	}
	stats := map[string]int{"total": 0, "pending": 0, "sent": 0, "failed": 0, "delivered": 0, "read": 0}
	rows, err := db.Query(ctx, `SELECT status, count(*) FROM notifications GROUP BY status`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var status string
		var count int
		if err := rows.Scan(&status, &count); err != nil {
			return nil, err
		}
		stats[status] = count
		stats["total"] += count
	}
	return stats, rows.Err()
}
