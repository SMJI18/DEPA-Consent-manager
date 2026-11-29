package services

import (
	"bytes"
	"crypto/hmac"
	"crypto/sha256"
	"depa-consent-backend/models"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"maps"
	"net/http"
	"net/url"
	"os"
	"strings"
	"sync"
	"time"
)

// WebhookService manages webhook deliveries
type WebhookService struct {
	client     *http.Client
	deliveries chan models.WebhookDelivery
	workers    int
	stopChan   chan bool
	wg         sync.WaitGroup
}

var (
	webhookService *WebhookService
	webhookOnce    sync.Once
)

// GetWebhookService returns the singleton webhook service
func GetWebhookService() *WebhookService {
	webhookOnce.Do(func() {
		webhookService = &WebhookService{
			client: &http.Client{
				Timeout:       20 * time.Second,
				CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
			},
			deliveries: make(chan models.WebhookDelivery, 1000),
			workers:    5,
			stopChan:   make(chan bool),
		}

		// Start worker goroutines
		for i := 0; i < webhookService.workers; i++ {
			webhookService.wg.Add(1)
			go webhookService.worker(i)
		}

		// Start retry processor
		webhookService.wg.Add(1)
		go webhookService.retryProcessor()

		// Subscribe to events
		webhookService.subscribeToEvents()
	})
	return webhookService
}

// subscribeToEvents subscribes to the event bus for webhook delivery
func (ws *WebhookService) subscribeToEvents() {
	eventBus := GetEventBus()
	subscriber := eventBus.Subscribe("webhook_service", EventFilter{
		EventTypes: []EventType{
			ConsentCreated, ConsentRevoked, RequestCreated,
			RequestApproved, RequestRejected, ArtifactCreated, ArtifactRevoked,
		},
	})

	go func() {
		for event := range subscriber.Channel {
			ws.processEvent(event)
		}
	}()
}

// processEvent processes an event and creates webhook deliveries
func (ws *WebhookService) processEvent(event Event) {
	organizationID, _ := event.Data["organization_id"].(string)
	if organizationID == "" {
		return
	}
	webhooks, err := models.GetActiveWebhooks()
	if err != nil {
		log.Printf("Failed to get active webhooks: %v", err)
		return
	}

	eventTypeStr := string(event.Type)

	for _, webhook := range webhooks {
		if webhook.OrganizationID != organizationID {
			continue
		}
		// Check if webhook is interested in this event type
		interested := false
		for _, eventType := range webhook.EventTypes {
			if eventType == eventTypeStr || eventType == "*" {
				interested = true
				break
			}
		}

		if !interested {
			continue
		}

		// Create webhook delivery
		delivery := models.WebhookDelivery{
			WebhookID:    webhook.ID,
			EventID:      event.ID,
			EventType:    eventTypeStr,
			Payload:      maps.Clone(event.Data),
			Status:       "pending",
			AttemptCount: 0,
		}

		// Add event metadata to payload
		delivery.Payload["event_id"] = event.ID
		delivery.Payload["event_type"] = eventTypeStr
		delivery.Payload["timestamp"] = event.Timestamp.Format(time.RFC3339)
		if event.UserID != nil {
			delivery.Payload["user_id"] = *event.UserID
		}
		if event.ClientID != nil {
			delivery.Payload["client_id"] = *event.ClientID
		}

		created, err := models.CreateWebhookDelivery(delivery)
		if err != nil {
			log.Printf("Failed to create webhook delivery: %v", err)
			continue
		}

		// Queue for delivery
		select {
		case ws.deliveries <- *created:
		default:
			log.Printf("Webhook delivery queue full, dropping delivery %s", created.ID)
		}
	}
}

// worker processes webhook deliveries
func (ws *WebhookService) worker(id int) {
	defer ws.wg.Done()

	log.Printf("Webhook worker %d started", id)

	for {
		select {
		case delivery := <-ws.deliveries:
			ws.deliverWebhook(delivery)
		case <-ws.stopChan:
			log.Printf("Webhook worker %d stopping", id)
			return
		}
	}
}

// deliverWebhook delivers a webhook to the target URL
func WebhookURLAllowed(destination string) bool {
	endpoint, err := url.Parse(destination)
	if err != nil || endpoint.Scheme != "https" || endpoint.User != nil || endpoint.Hostname() == "" ||
		(endpoint.Port() != "" && endpoint.Port() != "443") {
		return false
	}
	for _, host := range strings.Split(os.Getenv("WEBHOOK_ALLOWED_HOSTS"), ",") {
		if strings.EqualFold(strings.TrimSpace(host), endpoint.Hostname()) {
			return true
		}
	}
	return false
}

func (ws *WebhookService) deliverWebhook(delivery models.WebhookDelivery) {
	claimed, err := models.ClaimWebhookDelivery(delivery.ID)
	if err != nil || !claimed {
		return
	}

	// Get webhook details
	webhooks, err := models.GetActiveWebhooks()
	if err != nil {
		log.Printf("Failed to get webhooks for delivery %s: %v", delivery.ID, err)
		return
	}

	var webhook *models.Webhook
	for _, w := range webhooks {
		if w.ID == delivery.WebhookID {
			webhook = &w
			break
		}
	}

	if webhook == nil {
		ws.markDeliveryFailed(delivery.ID, "Webhook is not active", nil, nil)
		return
	}
	if !WebhookURLAllowed(webhook.URL) {
		ws.markDeliveryFailed(delivery.ID, "Webhook destination is not configured", nil, nil)
		return
	}

	// Update last triggered
	models.UpdateWebhookLastTriggered(webhook.ID)

	// Prepare payload
	payloadBytes, err := json.Marshal(delivery.Payload)
	if err != nil {
		log.Printf("Failed to marshal webhook payload: %v", err)
		ws.markDeliveryFailed(delivery.ID, "Failed to marshal payload", nil, nil)
		return
	}

	// Create HTTP request
	req, err := http.NewRequest("POST", webhook.URL, bytes.NewBuffer(payloadBytes))
	if err != nil {
		log.Printf("Failed to create webhook request: %v", err)
		ws.markDeliveryFailed(delivery.ID, "Failed to create request", nil, nil)
		return
	}

	// Set headers
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("User-Agent", "DEPA-Consent-Manager/1.0")
	req.Header.Set("X-Event-Type", delivery.EventType)
	req.Header.Set("X-Event-ID", delivery.EventID)
	req.Header.Set("X-Delivery-ID", delivery.ID)

	// Add HMAC signature if secret is provided
	if webhook.Secret != "" {
		signature := ws.generateSignature(payloadBytes, webhook.Secret)
		req.Header.Set("X-Signature-SHA256", signature)
	}

	// Make request
	resp, err := ws.client.Do(req)
	if err != nil {
		log.Printf("Webhook delivery failed for %s: %v", delivery.ID, err)
		ws.scheduleRetry(delivery, err.Error(), nil, nil)
		return
	}
	defer resp.Body.Close()

	// Read response
	responseBody, _ := io.ReadAll(io.LimitReader(resp.Body, 4096))
	responseStr := string(responseBody)

	// Check if successful
	if resp.StatusCode >= 200 && resp.StatusCode < 300 {
		log.Printf("Webhook delivery successful for %s: %d", delivery.ID, resp.StatusCode)
		models.UpdateWebhookDelivery(delivery.ID, "success", &resp.StatusCode, &responseStr, nil, nil)
		models.UpdateWebhookStatus(webhook.ID, "active", nil)
	} else {
		log.Printf("Webhook delivery failed for %s: %d", delivery.ID, resp.StatusCode)
		errorMsg := fmt.Sprintf("HTTP %d: %s", resp.StatusCode, responseStr)
		ws.scheduleRetry(delivery, errorMsg, &resp.StatusCode, &responseStr)
	}
}

// generateSignature generates HMAC-SHA256 signature for webhook payload
func (ws *WebhookService) generateSignature(payload []byte, secret string) string {
	h := hmac.New(sha256.New, []byte(secret))
	h.Write(payload)
	return "sha256=" + hex.EncodeToString(h.Sum(nil))
}

// markDeliveryFailed marks a delivery as permanently failed
func (ws *WebhookService) markDeliveryFailed(deliveryID, error string, statusCode *int, response *string) {
	models.UpdateWebhookDelivery(deliveryID, "failed", statusCode, response, &error, nil)
}

// scheduleRetry schedules a delivery for retry
func (ws *WebhookService) scheduleRetry(delivery models.WebhookDelivery, failure string, statusCode *int, response *string) {
	if delivery.AttemptCount >= 4 {
		ws.markDeliveryFailed(delivery.ID, failure, statusCode, response)
		return
	}
	nextRetry := time.Now().UTC().Add(time.Minute * time.Duration(1<<delivery.AttemptCount))
	models.UpdateWebhookDelivery(delivery.ID, "retrying", statusCode, response, &failure, &nextRetry)
}

// retryProcessor processes failed deliveries for retry
func (ws *WebhookService) retryProcessor() {
	defer ws.wg.Done()

	ticker := time.NewTicker(1 * time.Minute)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			ws.processRetries()
		case <-ws.stopChan:
			log.Println("Webhook retry processor stopping")
			return
		}
	}
}

// processRetries processes pending retries
func (ws *WebhookService) processRetries() {
	deliveries, err := models.GetPendingWebhookDeliveries()
	if err != nil {
		log.Printf("Failed to get pending webhook deliveries: %v", err)
		return
	}

	for _, delivery := range deliveries {
		select {
		case ws.deliveries <- delivery:
		default:
			log.Printf("Webhook delivery queue full, skipping retry for %s", delivery.ID)
		}
	}
}

// Stop stops the webhook service
func (ws *WebhookService) Stop() {
	close(ws.stopChan)
	ws.wg.Wait()
	log.Println("Webhook service stopped")
}

// ValidateWebhookSignature validates an incoming webhook signature
func ValidateWebhookSignature(payload []byte, signature, secret string) bool {
	if secret == "" || signature == "" {
		return false
	}

	// Remove "sha256=" prefix if present
	signature = strings.TrimPrefix(signature, "sha256=")

	expectedSignature := hmac.New(sha256.New, []byte(secret))
	expectedSignature.Write(payload)
	expected := hex.EncodeToString(expectedSignature.Sum(nil))

	return hmac.Equal([]byte(signature), []byte(expected))
}
