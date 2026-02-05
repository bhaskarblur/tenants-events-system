package dtos

import "time"

// CreateWebhookRequest represents the request body for creating a webhook
type CreateWebhookRequest struct {
	URL        string   `json:"url" binding:"required,url"`
	EventTypes []string `json:"event_types" binding:"required,min=1"`
}

// CreateWebhookResponse represents the response after creating a webhook
type CreateWebhookResponse struct {
	ID         string    `json:"id"`
	TenantID   string    `json:"tenant_id"`
	URL        string    `json:"url"`
	EventTypes []string  `json:"event_types"`
	Active     bool      `json:"active"`
	CreatedAt  time.Time `json:"created_at"`
}

// WebhookInfo represents webhook information
type WebhookInfo struct {
	ID         string    `json:"id"`
	TenantID   string    `json:"tenant_id"`
	URL        string    `json:"url"`
	EventTypes []string  `json:"event_types"`
	Active     bool      `json:"active"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}

// ListWebhooksResponse represents a list of webhooks
type ListWebhooksResponse struct {
	Webhooks []WebhookInfo `json:"webhooks"`
}

// DeleteWebhookResponse represents the response after deleting a webhook
type DeleteWebhookResponse struct {
	Success bool   `json:"success"`
	Message string `json:"message"`
}
