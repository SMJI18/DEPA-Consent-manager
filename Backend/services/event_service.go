package services

import (
	"depa-consent-backend/models"
	"github.com/google/uuid"
	"log"
	"sync"
	"time"
)

// EventType represents different types of events in the system
type EventType string

const (
	ConsentCreated  EventType = "consent_created"
	ConsentRevoked  EventType = "consent_revoked"
	ConsentVerified EventType = "consent_verified"
	RequestCreated  EventType = "request_created"
	RequestApproved EventType = "request_approved"
	RequestRejected EventType = "request_rejected"
	RequestExpired  EventType = "request_expired"
	AuditLogCreated EventType = "audit_log_created"
	AssetCreated    EventType = "asset_created"
	ArtifactCreated EventType = "artifact_created"
	ArtifactRevoked EventType = "artifact_revoked"
)

// Event represents a system event
type Event struct {
	ID        string                 `json:"id"`
	Type      EventType              `json:"type"`
	Source    string                 `json:"source"`
	UserID    *string                `json:"user_id,omitempty"`
	ClientID  *string                `json:"client_id,omitempty"`
	Data      map[string]interface{} `json:"data"`
	Timestamp time.Time              `json:"timestamp"`
}

// EventSubscriber represents a subscriber to events
type EventSubscriber struct {
	ID       string
	Channel  chan Event
	Filter   EventFilter
	Active   bool
	LastSeen time.Time
}

// EventFilter defines filtering criteria for events
type EventFilter struct {
	EventTypes []EventType `json:"event_types,omitempty"`
	UserID     *string     `json:"user_id,omitempty"`
	ClientID   *string     `json:"client_id,omitempty"`
}

// EventBus manages event publishing and subscription
type EventBus struct {
	subscribers map[string]*EventSubscriber
	mutex       sync.RWMutex
	buffer      []Event
	bufferSize  int
}

var (
	globalEventBus *EventBus
	once           sync.Once
)

// GetEventBus returns the singleton event bus instance
func GetEventBus() *EventBus {
	once.Do(func() {
		globalEventBus = &EventBus{
			subscribers: make(map[string]*EventSubscriber),
			buffer:      make([]Event, 0),
			bufferSize:  1000, // Keep last 1000 events
		}

	})
	return globalEventBus
}

// PublishEvent publishes an event to all subscribers
func (eb *EventBus) PublishEvent(event Event) {
	eb.mutex.Lock()
	defer eb.mutex.Unlock()

	if event.ID == "" {
		event.ID = uuid.NewString()
	}

	// Add timestamp if not set
	if event.Timestamp.IsZero() {
		event.Timestamp = time.Now().UTC()
	}

	// Add to buffer
	eb.buffer = append(eb.buffer, event)
	if len(eb.buffer) > eb.bufferSize {
		eb.buffer = eb.buffer[1:] // Remove oldest event
	}

	// Send to subscribers
	for _, subscriber := range eb.subscribers {
		if subscriber.Active && eb.matchesFilter(event, subscriber.Filter) {
			select {
			case subscriber.Channel <- event:
				subscriber.LastSeen = time.Now()
			default:
				// Channel is full, skip this subscriber
				log.Printf("Event channel full for subscriber %s", subscriber.ID)
			}
		}
	}

	// Also persist important events to database
	if eb.shouldPersistEvent(event.Type) {
		go eb.persistEvent(event)
	}
}

// Subscribe creates a new subscription to events
func (eb *EventBus) Subscribe(subscriberID string, filter EventFilter) *EventSubscriber {
	eb.mutex.Lock()
	defer eb.mutex.Unlock()

	// Close existing subscription if exists
	if existing, exists := eb.subscribers[subscriberID]; exists {
		existing.Active = false
		close(existing.Channel)
	}

	subscriber := &EventSubscriber{
		ID:       subscriberID,
		Channel:  make(chan Event, 100), // Buffer 100 events
		Filter:   filter,
		Active:   true,
		LastSeen: time.Now(),
	}

	eb.subscribers[subscriberID] = subscriber
	return subscriber
}

// Unsubscribe removes a subscription
func (eb *EventBus) Unsubscribe(subscriberID string) {
	eb.mutex.Lock()
	defer eb.mutex.Unlock()

	if subscriber, exists := eb.subscribers[subscriberID]; exists {
		subscriber.Active = false
		close(subscriber.Channel)
		delete(eb.subscribers, subscriberID)
	}
}

// GetRecentEvents returns recent events matching the filter
func (eb *EventBus) GetRecentEvents(filter EventFilter, limit int) []Event {
	eb.mutex.RLock()
	defer eb.mutex.RUnlock()

	var filtered []Event
	for i := len(eb.buffer) - 1; i >= 0 && len(filtered) < limit; i-- {
		event := eb.buffer[i]
		if eb.matchesFilter(event, filter) {
			filtered = append(filtered, event)
		}
	}

	return filtered
}

// matchesFilter checks if an event matches the given filter
func (eb *EventBus) matchesFilter(event Event, filter EventFilter) bool {
	// Check event types
	if len(filter.EventTypes) > 0 {
		found := false
		for _, eventType := range filter.EventTypes {
			if event.Type == eventType {
				found = true
				break
			}
		}
		if !found {
			return false
		}
	}

	// Check user ID
	if filter.UserID != nil && (event.UserID == nil || *event.UserID != *filter.UserID) {
		return false
	}

	// Check client ID
	if filter.ClientID != nil && (event.ClientID == nil || *event.ClientID != *filter.ClientID) {
		return false
	}

	return true
}

// shouldPersistEvent determines if an event should be persisted to database
func (eb *EventBus) shouldPersistEvent(eventType EventType) bool {
	persistentEvents := []EventType{
		ConsentCreated, ConsentRevoked, RequestCreated,
		RequestApproved, RequestRejected, ArtifactCreated, ArtifactRevoked,
	}

	for _, persistentType := range persistentEvents {
		if eventType == persistentType {
			return true
		}
	}
	return false
}

// persistEvent saves important events to database
func (eb *EventBus) persistEvent(event Event) {
	// Convert to ConsentEvent model
	consentEvent := models.ConsentEvent{
		EventType: string(event.Type),
		ActorType: event.Source,

		Payload: event.Data,
	}

	// Extract consent ID from event data if available
	if consentID, ok := event.Data["artifact_id"].(string); ok {
		consentEvent.ConsentID = consentID
	}

	// Set user ID if available
	if event.UserID != nil {
		consentEvent.UserID = *event.UserID
	} else if userID, ok := event.Data["user_id"].(string); ok {
		consentEvent.UserID = userID
	}

	_, err := models.CreateConsentEvent(consentEvent)
	if err != nil {
		log.Printf("Failed to persist event to database: %v", err)
	}
}

// Helper functions for publishing specific events

func PublishConsentCreated(userID, consentID string, data map[string]interface{}) {
	data["consent_id"] = consentID
	event := Event{

		Type:   ConsentCreated,
		Source: "consent_service",
		UserID: &userID,
		Data:   data,
	}
	GetEventBus().PublishEvent(event)
}

func PublishConsentRevoked(userID, consentID string, data map[string]interface{}) {
	data["consent_id"] = consentID
	event := Event{

		Type:   ConsentRevoked,
		Source: "consent_service",
		UserID: &userID,
		Data:   data,
	}
	GetEventBus().PublishEvent(event)
}

func PublishConsentVerified(userID, clientID string, data map[string]interface{}) {
	event := Event{
		Type:     ConsentVerified,
		Source:   "verify_service",
		UserID:   &userID,
		ClientID: &clientID,
		Data:     data,
	}
	GetEventBus().PublishEvent(event)
}

func PublishRequestCreated(userID, requestID string, data map[string]interface{}) {
	data["request_id"] = requestID
	event := Event{

		Type:   RequestCreated,
		Source: "request_service",
		UserID: &userID,
		Data:   data,
	}
	GetEventBus().PublishEvent(event)
}

func PublishRequestApproved(userID, requestID string, data map[string]interface{}) {
	data["request_id"] = requestID
	event := Event{

		Type:   RequestApproved,
		Source: "request_service",
		UserID: &userID,
		Data:   data,
	}
	GetEventBus().PublishEvent(event)
}

func PublishRequestRejected(userID, requestID string, data map[string]interface{}) {
	data["request_id"] = requestID
	event := Event{

		Type:   RequestRejected,
		Source: "request_service",
		UserID: &userID,
		Data:   data,
	}
	GetEventBus().PublishEvent(event)
}
