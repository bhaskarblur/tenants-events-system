package dtos

import (
	"time"
	"virallens/internal/models"
)

// IngestEventRequest represents the request body for event ingestion
type IngestEventRequest struct {
	TenantID  string          `json:"tenant_id" binding:"required"`
	EventType string          `json:"event_type" binding:"required"`
	Timestamp time.Time       `json:"timestamp" binding:"required"`
	Metadata  models.Metadata `json:"metadata"`
}

// IngestEventResponse represents the response after ingesting an event
type IngestEventResponse struct {
	ID        string          `json:"id"`
	TenantID  string          `json:"tenant_id"`
	EventType string          `json:"event_type"`
	Timestamp time.Time       `json:"timestamp"`
	Metadata  models.Metadata `json:"metadata"`
	Summary   string          `json:"summary,omitempty"`
	CreatedAt time.Time       `json:"created_at"`
}

// GetEventsResponse represents the response for getting events
type GetEventsResponse struct {
	Events     []EventInfo `json:"events"`
	NextCursor *string     `json:"next_cursor,omitempty"`
}

// EventInfo represents event information
type EventInfo struct {
	ID        string          `json:"id"`
	TenantID  string          `json:"tenant_id"`
	EventType string          `json:"event_type"`
	Timestamp time.Time       `json:"timestamp"`
	Metadata  models.Metadata `json:"metadata"`
	Summary   string          `json:"summary,omitempty"`
	CreatedAt time.Time       `json:"created_at"`
}

// EventsQueryParams represents query parameters for fetching events
type EventsQueryParams struct {
	EventType string
	Search    string
	Cursor    string
	Limit     int
}
