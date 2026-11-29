package services

import (
	"bytes"
	"depa-consent-backend/models"
	"fmt"
	"log"
	"net/smtp"
	"os"
	"strings"
	"sync"
	"text/template"
	"time"
)

// NotificationService manages notification delivery
type NotificationService struct {
	emailConfig   EmailConfig
	workers       int
	notifications chan models.Notification
	stopChan      chan bool
	wg            sync.WaitGroup
}

// EmailConfig holds email service configuration
type EmailConfig struct {
	SMTPHost    string
	SMTPPort    string
	Username    string
	Password    string
	FromAddress string
	FromName    string
}

var (
	notificationService *NotificationService
	notificationOnce    sync.Once
)

// GetNotificationService returns the singleton notification service
func GetNotificationService() *NotificationService {
	notificationOnce.Do(func() {
		notificationService = &NotificationService{
			emailConfig: EmailConfig{
				SMTPHost:    os.Getenv("SMTP_HOST"),
				SMTPPort:    os.Getenv("SMTP_PORT"),
				Username:    os.Getenv("SMTP_USERNAME"),
				Password:    os.Getenv("SMTP_PASSWORD"),
				FromAddress: os.Getenv("SMTP_FROM"),
				FromName:    "DEPA Consent Manager",
			},
			workers:       3,
			notifications: make(chan models.Notification, 1000),
			stopChan:      make(chan bool),
		}

		// Start worker goroutines
		for i := 0; i < notificationService.workers; i++ {
			notificationService.wg.Add(1)
			go notificationService.worker(i)
		}

		// Start scheduler
		notificationService.wg.Add(1)
		go notificationService.scheduler()

		// Subscribe to events for automatic notifications
		notificationService.subscribeToEvents()
	})
	return notificationService
}

// subscribeToEvents subscribes to events that should trigger notifications
func (ns *NotificationService) subscribeToEvents() {
	eventBus := GetEventBus()
	subscriber := eventBus.Subscribe("notification_service", EventFilter{
		EventTypes: []EventType{
			ConsentCreated, ConsentRevoked, RequestCreated,
			RequestApproved, RequestRejected,
		},
	})

	go func() {
		for event := range subscriber.Channel {
			ns.handleEvent(event)
		}
	}()
}

// handleEvent processes events and creates appropriate notifications
func (ns *NotificationService) handleEvent(event Event) {
	switch event.Type {
	case ConsentCreated:
		ns.createConsentNotification(event, "Consent Granted", "Your consent has been successfully granted.")
	case ConsentRevoked:
		ns.createConsentNotification(event, "Consent Revoked", "Your consent has been revoked.")
	case RequestCreated:
		ns.createRequestNotification(event, "New Consent Request", "You have received a new consent request.")
	case RequestApproved:
		ns.createRequestNotification(event, "Request Approved", "Your consent request has been approved.")
	case RequestRejected:
		ns.createRequestNotification(event, "Request Rejected", "Your consent request has been rejected.")
	}
}

// createConsentNotification creates notifications for consent events
func (ns *NotificationService) createConsentNotification(event Event, title, message string) {
	if event.UserID == nil {
		return
	}

	// Get user's notification preferences
	preferences, err := models.GetNotificationPreferences(*event.UserID)
	if err != nil {
		log.Printf("Failed to get notification preferences for user %s: %v", *event.UserID, err)
		return
	}

	// Create notifications based on preferences
	for _, pref := range preferences {
		if !pref.Enabled {
			continue
		}

		// Check if user wants notifications for this event type
		eventTypeStr := string(event.Type)
		wantsNotification := false
		for _, eventType := range pref.EventTypes {
			if eventType == eventTypeStr || eventType == "*" {
				wantsNotification = true
				break
			}
		}

		if !wantsNotification {
			continue
		}

		notification := models.Notification{
			Type:          pref.NotificationType,
			RecipientID:   *event.UserID,
			RecipientType: "user",
			Title:         title,
			Message:       message,
			Data:          event.Data,
			Priority:      models.NotificationPriorityMedium,
		}

		// Set channel based on notification type
		switch pref.NotificationType {
		case models.NotificationTypeEmail:
			// Get user email (you'd implement GetUserByID)
			notification.Channel = "user@example.com" // Placeholder
		case models.NotificationTypeSMS:
			// Get user phone (you'd implement GetUserByID)
			notification.Channel = "+1234567890" // Placeholder
		}

		created, err := models.CreateNotification(notification)
		if err != nil {
			log.Printf("Failed to create notification: %v", err)
			continue
		}

		// Queue for delivery
		select {
		case ns.notifications <- *created:
		default:
			log.Printf("Notification queue full, dropping notification %s", created.ID)
		}
	}
}

// createRequestNotification creates notifications for request events
func (ns *NotificationService) createRequestNotification(event Event, title, message string) {
	// Similar to createConsentNotification but for request events
	ns.createConsentNotification(event, title, message)
}

// SendNotification sends a notification immediately
func (ns *NotificationService) SendNotification(notification models.Notification) error {
	created, err := models.CreateNotification(notification)
	if err != nil {
		return err
	}

	// Queue for immediate delivery
	select {
	case ns.notifications <- *created:
		return nil
	default:
		return fmt.Errorf("notification queue full")
	}
}

// worker processes notifications
func (ns *NotificationService) worker(id int) {
	defer ns.wg.Done()

	log.Printf("Notification worker %d started", id)

	for {
		select {
		case notification := <-ns.notifications:
			ns.deliverNotification(notification)
		case <-ns.stopChan:
			log.Printf("Notification worker %d stopping", id)
			return
		}
	}
}

// deliverNotification delivers a notification based on its type
func (ns *NotificationService) deliverNotification(notification models.Notification) {
	var err error

	switch notification.Type {
	case models.NotificationTypeEmail:
		err = ns.sendEmail(notification)
	case models.NotificationTypeSMS:
		err = ns.sendSMS(notification)
	case models.NotificationTypePush:
		err = ns.sendPush(notification)
	case models.NotificationTypeInApp:
		err = ns.sendInApp(notification)
	default:
		err = fmt.Errorf("unknown notification type: %s", notification.Type)
	}

	if err != nil {
		log.Printf("Failed to deliver notification %s: %v", notification.ID, err)
		errorStr := err.Error()
		models.UpdateNotificationStatus(notification.ID, models.NotificationStatusFailed, &errorStr)
	} else {
		log.Printf("Successfully delivered notification %s", notification.ID)
		models.UpdateNotificationStatus(notification.ID, models.NotificationStatusSent, nil)
	}
}

// sendEmail sends an email notification
func (ns *NotificationService) sendEmail(notification models.Notification) error {
	if ns.emailConfig.SMTPHost == "" || ns.emailConfig.SMTPPort == "" || ns.emailConfig.FromAddress == "" ||
		ns.emailConfig.Username == "" || ns.emailConfig.Password == "" {
		return fmt.Errorf("SMTP provider is not configured")
	}

	// Render email template
	subject := notification.Title
	body := notification.Message

	if notification.TemplateID != nil {
		template, err := models.GetNotificationTemplate(*notification.TemplateID)
		if err == nil {
			subject = ns.renderTemplate(template.Subject, notification.Data)
			body = ns.renderTemplate(template.Body, notification.Data)
		}
	}

	// Create email message
	msg := fmt.Sprintf("From: %s <%s>\r\n", ns.emailConfig.FromName, ns.emailConfig.FromAddress)
	msg += fmt.Sprintf("To: %s\r\n", notification.Channel)
	msg += fmt.Sprintf("Subject: %s\r\n", subject)
	msg += "Content-Type: text/html; charset=UTF-8\r\n"
	msg += "\r\n"
	msg += body

	// Send email
	auth := smtp.PlainAuth("", ns.emailConfig.Username, ns.emailConfig.Password, ns.emailConfig.SMTPHost)
	addr := ns.emailConfig.SMTPHost + ":" + ns.emailConfig.SMTPPort

	return smtp.SendMail(addr, auth, ns.emailConfig.FromAddress, []string{notification.Channel}, []byte(msg))
}

// sendSMS sends an SMS notification
func (ns *NotificationService) sendSMS(notification models.Notification) error {
	return fmt.Errorf("SMS provider is not configured")
}

// sendPush sends a push notification
func (ns *NotificationService) sendPush(notification models.Notification) error {
	return fmt.Errorf("push provider is not configured")
}

// sendInApp sends an in-app notification via WebSocket
func (ns *NotificationService) sendInApp(notification models.Notification) error {
	// Send via WebSocket
	wsHub := GetWebSocketHub()
	message := WebSocketMessage{
		Type: "notification",
		Data: map[string]interface{}{
			"id":       notification.ID,
			"title":    notification.Title,
			"message":  notification.Message,
			"priority": notification.Priority,
			"data":     notification.Data,
		},
		Timestamp: time.Now().UTC(),
	}

	wsHub.SendToUser(notification.RecipientID, message)
	return nil
}

// renderTemplate renders a template with data
func (ns *NotificationService) renderTemplate(templateStr string, data map[string]interface{}) string {
	tmpl, err := template.New("notification").Parse(templateStr)
	if err != nil {
		return templateStr
	}

	var buf bytes.Buffer
	err = tmpl.Execute(&buf, data)
	if err != nil {
		return templateStr
	}

	return buf.String()
}

// scheduler processes scheduled notifications
func (ns *NotificationService) scheduler() {
	defer ns.wg.Done()

	ticker := time.NewTicker(1 * time.Minute)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			ns.processScheduledNotifications()
		case <-ns.stopChan:
			log.Println("Notification scheduler stopping")
			return
		}
	}
}

// processScheduledNotifications processes notifications that are ready to be sent
func (ns *NotificationService) processScheduledNotifications() {
	notifications, err := models.GetPendingNotifications(100)
	if err != nil {
		log.Printf("Failed to get pending notifications: %v", err)
		return
	}

	for _, notification := range notifications {
		select {
		case ns.notifications <- notification:
		default:
			log.Printf("Notification queue full, skipping notification %s", notification.ID)
		}
	}
}

// SendBulkNotification sends notifications to multiple recipients
func (ns *NotificationService) SendBulkNotification(recipients []string, notification models.Notification) error {
	for _, recipientID := range recipients {
		bulkNotification := notification
		bulkNotification.RecipientID = recipientID

		err := ns.SendNotification(bulkNotification)
		if err != nil {
			log.Printf("Failed to send bulk notification to %s: %v", recipientID, err)
		}
	}

	return nil
}

// CreateNotificationFromTemplate creates a notification from a template
func (ns *NotificationService) CreateNotificationFromTemplate(templateID, recipientID string, data map[string]interface{}) error {
	template, err := models.GetNotificationTemplate(templateID)
	if err != nil {
		return err
	}

	notification := models.Notification{
		Type:          template.Type,
		RecipientID:   recipientID,
		RecipientType: "user",
		Title:         ns.renderTemplate(template.Subject, data),
		Message:       ns.renderTemplate(template.Body, data),
		Data:          data,
		TemplateID:    &templateID,
		Priority:      models.NotificationPriorityMedium,
	}

	return ns.SendNotification(notification)
}

// Stop stops the notification service
func (ns *NotificationService) Stop() {
	close(ns.stopChan)
	ns.wg.Wait()
	log.Println("Notification service stopped")
}

// Helper functions for creating specific notification types

// SendConsentApprovalNotification sends a notification when consent is approved
func SendConsentApprovalNotification(userID, consentID string, purposes []string) {
	ns := GetNotificationService()

	notification := models.Notification{
		Type:          models.NotificationTypeEmail,
		RecipientID:   userID,
		RecipientType: "user",
		Title:         "Consent Request Approved",
		Message:       fmt.Sprintf("Your consent request has been approved for: %s", strings.Join(purposes, ", ")),
		Data: map[string]interface{}{
			"consent_id": consentID,
			"purposes":   purposes,
		},
		Priority: models.NotificationPriorityHigh,
	}

	ns.SendNotification(notification)
}

// SendComplianceAlert sends a compliance-related alert
func SendComplianceAlert(adminID, alertType, message string, data map[string]interface{}) {
	ns := GetNotificationService()

	notification := models.Notification{
		Type:          models.NotificationTypeEmail,
		RecipientID:   adminID,
		RecipientType: "admin",
		Title:         fmt.Sprintf("Compliance Alert: %s", alertType),
		Message:       message,
		Data:          data,
		Priority:      models.NotificationPriorityCritical,
	}

	ns.SendNotification(notification)
}

// SendSystemMaintenanceNotification sends system maintenance notifications
func SendSystemMaintenanceNotification(userIDs []string, maintenanceWindow string) {
	ns := GetNotificationService()

	notification := models.Notification{
		Type:          models.NotificationTypeEmail,
		RecipientType: "user",
		Title:         "Scheduled System Maintenance",
		Message:       fmt.Sprintf("System maintenance is scheduled for %s. Some features may be temporarily unavailable.", maintenanceWindow),
		Data: map[string]interface{}{
			"maintenance_window": maintenanceWindow,
		},
		Priority: models.NotificationPriorityMedium,
	}

	ns.SendBulkNotification(userIDs, notification)
}
