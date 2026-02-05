package repository

import (
	"database/sql"
	"fmt"
	"virallens/internal/api/dtos"
	"virallens/internal/models"

	"github.com/google/uuid"
	"github.com/lib/pq"
)

// TenantRepository handles tenant data operations
type TenantRepository struct {
	db *sql.DB
}

// NewTenantRepository creates a new tenant repository
func NewTenantRepository(db *sql.DB) *TenantRepository {
	return &TenantRepository{db: db}
}

// Create creates a new tenant
func (r *TenantRepository) Create(name string) (*models.Tenant, error) {
	tenant := &models.Tenant{
		ID:     uuid.New().String(),
		Name:   name,
		APIKey: uuid.New().String(),
	}

	query := `INSERT INTO tenants (id, name, api_key) VALUES ($1, $2, $3) RETURNING created_at, updated_at`
	err := r.db.QueryRow(query, tenant.ID, tenant.Name, tenant.APIKey).Scan(&tenant.CreatedAt, &tenant.UpdatedAt)
	if err != nil {
		return nil, fmt.Errorf("failed to create tenant: %w", err)
	}

	return tenant, nil
}

// GetByAPIKey retrieves a tenant by API key
func (r *TenantRepository) GetByAPIKey(apiKey string) (*models.Tenant, error) {
	tenant := &models.Tenant{}
	query := `SELECT id, name, api_key, created_at, updated_at FROM tenants WHERE api_key = $1`
	err := r.db.QueryRow(query, apiKey).Scan(&tenant.ID, &tenant.Name, &tenant.APIKey, &tenant.CreatedAt, &tenant.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return tenant, nil
}

// GetByID retrieves a tenant by ID
func (r *TenantRepository) GetByID(id string) (*models.Tenant, error) {
	tenant := &models.Tenant{}
	query := `SELECT id, name, api_key, created_at, updated_at FROM tenants WHERE id = $1`
	err := r.db.QueryRow(query, id).Scan(&tenant.ID, &tenant.Name, &tenant.APIKey, &tenant.CreatedAt, &tenant.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return tenant, nil
}

// List retrieves all tenants
func (r *TenantRepository) List() ([]*models.Tenant, error) {
	query := `SELECT id, name, api_key, created_at, updated_at FROM tenants ORDER BY created_at DESC`
	rows, err := r.db.Query(query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var tenants []*models.Tenant
	for rows.Next() {
		tenant := &models.Tenant{}
		if err := rows.Scan(&tenant.ID, &tenant.Name, &tenant.APIKey, &tenant.CreatedAt, &tenant.UpdatedAt); err != nil {
			return nil, err
		}
		tenants = append(tenants, tenant)
	}

	return tenants, nil
}

// EventRepository handles event data operations
type EventRepository struct {
	db *sql.DB
}

// NewEventRepository creates a new event repository
func NewEventRepository(db *sql.DB) *EventRepository {
	return &EventRepository{db: db}
}

// Create creates a new event
func (r *EventRepository) Create(event *models.Event) error {
	event.ID = uuid.New().String()
	query := `INSERT INTO events (id, tenant_id, event_type, timestamp, metadata, summary) 
	          VALUES ($1, $2, $3, $4, $5, $6) RETURNING created_at`
	err := r.db.QueryRow(query, event.ID, event.TenantID, event.EventType, event.Timestamp, event.Metadata, event.Summary).Scan(&event.CreatedAt)
	return err
}

// Update updates an existing event (typically for updating summary)
func (r *EventRepository) Update(event *models.Event) error {
	query := `UPDATE events SET summary = $1 WHERE id = $2`
	_, err := r.db.Exec(query, event.Summary, event.ID)
	return err
}

// GetByTenant retrieves events for a tenant with filtering and pagination
func (r *EventRepository) GetByTenant(tenantID string, params dtos.EventsQueryParams) ([]*models.Event, string, error) {
	var args []interface{}
	argCount := 1

	query := `SELECT id, tenant_id, event_type, timestamp, metadata, summary, seen, created_at FROM events WHERE tenant_id = $1`
	args = append(args, tenantID)
	argCount++

	// Filter by event type
	if params.EventType != "" {
		query += fmt.Sprintf(" AND event_type = $%d", argCount)
		args = append(args, params.EventType)
		argCount++
	}

	// Full-text search
	if params.Search != "" {
		query += fmt.Sprintf(" AND search_vector @@ plainto_tsquery('english', $%d)", argCount)
		args = append(args, params.Search)
		argCount++
	}

	// Cursor-based pagination
	if params.Cursor != "" {
		query += fmt.Sprintf(" AND created_at < (SELECT created_at FROM events WHERE id = $%d)", argCount)
		args = append(args, params.Cursor)
		argCount++
	}

	query += " ORDER BY created_at DESC"

	// Limit
	limit := params.Limit
	if limit <= 0 || limit > 100 {
		limit = 20
	}
	query += fmt.Sprintf(" LIMIT $%d", argCount)
	args = append(args, limit+1) // Fetch one extra to determine if there are more

	rows, err := r.db.Query(query, args...)
	if err != nil {
		return nil, "", err
	}
	defer rows.Close()

	var events []*models.Event
	for rows.Next() {
		event := &models.Event{}
		if err := rows.Scan(&event.ID, &event.TenantID, &event.EventType, &event.Timestamp, &event.Metadata, &event.Summary, &event.Seen, &event.CreatedAt); err != nil {
			return nil, "", err
		}
		events = append(events, event)
	}

	// Determine next cursor
	var nextCursor string
	if len(events) > limit {
		nextCursor = events[limit-1].ID
		events = events[:limit]
	}

	return events, nextCursor, nil
}

// GetUnseenEvents retrieves all unseen events for a tenant
func (r *EventRepository) GetUnseenEvents(tenantID string, limit int) ([]*models.Event, error) {
	if limit <= 0 || limit > 100 {
		limit = 50
	}

	query := `SELECT id, tenant_id, event_type, timestamp, metadata, summary, seen, created_at 
	          FROM events 
	          WHERE tenant_id = $1 AND seen = false 
	          ORDER BY created_at DESC 
	          LIMIT $2`

	rows, err := r.db.Query(query, tenantID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var events []*models.Event
	for rows.Next() {
		event := &models.Event{}
		if err := rows.Scan(&event.ID, &event.TenantID, &event.EventType, &event.Timestamp, &event.Metadata, &event.Summary, &event.Seen, &event.CreatedAt); err != nil {
			return nil, err
		}
		events = append(events, event)
	}

	return events, nil
}

// MarkAsSeen marks multiple events as seen
func (r *EventRepository) MarkAsSeen(eventIDs []string) error {
	if len(eventIDs) == 0 {
		return nil
	}

	query := `UPDATE events SET seen = true WHERE id = ANY($1)`
	_, err := r.db.Exec(query, pq.Array(eventIDs))
	return err
}

// WebhookRepository handles webhook data operations
type WebhookRepository struct {
	db *sql.DB
}

// NewWebhookRepository creates a new webhook repository
func NewWebhookRepository(db *sql.DB) *WebhookRepository {
	return &WebhookRepository{db: db}
}

// Create creates a new webhook
func (r *WebhookRepository) Create(tenantID, url string, eventTypes []string) (*models.Webhook, error) {
	webhook := &models.Webhook{
		ID:         uuid.New().String(),
		TenantID:   tenantID,
		URL:        url,
		EventTypes: eventTypes,
		Active:     true,
	}

	query := `INSERT INTO webhooks (id, tenant_id, url, event_types) VALUES ($1, $2, $3, $4) RETURNING created_at, updated_at`
	err := r.db.QueryRow(query, webhook.ID, webhook.TenantID, webhook.URL, pq.Array(webhook.EventTypes)).Scan(&webhook.CreatedAt, &webhook.UpdatedAt)
	if err != nil {
		return nil, err
	}

	return webhook, nil
}

// GetByTenant retrieves active webhooks for a tenant
func (r *WebhookRepository) GetByTenant(tenantID string) ([]*models.Webhook, error) {
	query := `SELECT id, tenant_id, url, event_types, active, created_at, updated_at FROM webhooks WHERE tenant_id = $1 AND active = true`
	rows, err := r.db.Query(query, tenantID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var webhooks []*models.Webhook
	for rows.Next() {
		webhook := &models.Webhook{}
		if err := rows.Scan(&webhook.ID, &webhook.TenantID, &webhook.URL, pq.Array(&webhook.EventTypes), &webhook.Active, &webhook.CreatedAt, &webhook.UpdatedAt); err != nil {
			return nil, err
		}
		webhooks = append(webhooks, webhook)
	}

	return webhooks, nil
}

// GetMatchingWebhooks retrieves webhooks that match a specific event type
func (r *WebhookRepository) GetMatchingWebhooks(tenantID, eventType string) ([]*models.Webhook, error) {
	query := `SELECT id, tenant_id, url, event_types, active, created_at, updated_at 
	          FROM webhooks 
	          WHERE tenant_id = $1 AND active = true AND $2 = ANY(event_types)`
	rows, err := r.db.Query(query, tenantID, eventType)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var webhooks []*models.Webhook
	for rows.Next() {
		webhook := &models.Webhook{}
		if err := rows.Scan(&webhook.ID, &webhook.TenantID, &webhook.URL, pq.Array(&webhook.EventTypes), &webhook.Active, &webhook.CreatedAt, &webhook.UpdatedAt); err != nil {
			return nil, err
		}
		webhooks = append(webhooks, webhook)
	}

	return webhooks, nil
}

// Delete soft deletes a webhook
func (r *WebhookRepository) Delete(id string) error {
	query := `UPDATE webhooks SET active = false WHERE id = $1`
	_, err := r.db.Exec(query, id)
	return err
}

// List retrieves all webhooks for a tenant
func (r *WebhookRepository) List(tenantID string) ([]*models.Webhook, error) {
	query := `SELECT id, tenant_id, url, event_types, active, created_at, updated_at FROM webhooks WHERE tenant_id = $1 ORDER BY created_at DESC`
	rows, err := r.db.Query(query, tenantID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var webhooks []*models.Webhook
	for rows.Next() {
		webhook := &models.Webhook{}
		if err := rows.Scan(&webhook.ID, &webhook.TenantID, &webhook.URL, pq.Array(&webhook.EventTypes), &webhook.Active, &webhook.CreatedAt, &webhook.UpdatedAt); err != nil {
			return nil, err
		}
		webhooks = append(webhooks, webhook)
	}

	return webhooks, nil
}
