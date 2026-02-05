package models

import (
	"database/sql/driver"
	"encoding/json"
	"time"
)

// Tenant represents a tenant in the system
type Tenant struct {
	ID        string    `json:"id" db:"id"`
	Name      string    `json:"name" db:"name"`
	APIKey    string    `json:"api_key" db:"api_key"`
	CreatedAt time.Time `json:"created_at" db:"created_at"`
	UpdatedAt time.Time `json:"updated_at" db:"updated_at"`
}

// Event represents an event in the system
type Event struct {
	ID        string    `json:"id" db:"id"`
	TenantID  string    `json:"tenant_id" db:"tenant_id"`
	EventType string    `json:"event_type" db:"event_type"`
	Timestamp time.Time `json:"timestamp" db:"timestamp"`
	Metadata  Metadata  `json:"metadata" db:"metadata"`
	Summary   string    `json:"summary,omitempty" db:"summary"`
	Seen      bool      `json:"seen" db:"seen"`
	CreatedAt time.Time `json:"created_at" db:"created_at"`
}

// Metadata is a JSON field
type Metadata map[string]interface{}

func (m Metadata) Value() (driver.Value, error) {
	return json.Marshal(m)
}

func (m *Metadata) Scan(value interface{}) error {
	if value == nil {
		*m = make(Metadata)
		return nil
	}
	bytes, ok := value.([]byte)
	if !ok {
		return nil
	}
	return json.Unmarshal(bytes, m)
}

// Webhook represents a webhook configuration
type Webhook struct {
	ID         string    `json:"id" db:"id"`
	TenantID   string    `json:"tenant_id" db:"tenant_id"`
	URL        string    `json:"url" db:"url"`
	EventTypes []string  `json:"event_types" db:"event_types"`
	Active     bool      `json:"active" db:"active"`
	CreatedAt  time.Time `json:"created_at" db:"created_at"`
	UpdatedAt  time.Time `json:"updated_at" db:"updated_at"`
}

// IngestEventRequest represents the request body for event ingestion
type IngestEventRequest struct {
	TenantID  string    `json:"tenant_id" binding:"required"`
	EventType string    `json:"event_type" binding:"required"`
	Timestamp time.Time `json:"timestamp" binding:"required"`
	Metadata  Metadata  `json:"metadata"`
}

// CreateTenantRequest represents the request body for creating a tenant
type CreateTenantRequest struct {
	Name string `json:"name" binding:"required"`
}

// CreateWebhookRequest represents the request body for creating a webhook
type CreateWebhookRequest struct {
	URL        string   `json:"url" binding:"required"`
	EventTypes []string `json:"event_types" binding:"required"`
}

// EventsQueryParams represents query parameters for fetching events
type EventsQueryParams struct {
	EventType string
	Search    string
	Cursor    string
	Limit     int
}
