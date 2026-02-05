package handlers

import (
	"log"
	"net/http"
	"strconv"
	"virallens/internal/api/dtos"
	"virallens/internal/llm"
	"virallens/internal/models"
	"virallens/internal/repository"

	"github.com/gin-gonic/gin"
)

type EventHandler struct {
	eventRepo *repository.EventRepository
	llmClient llm.Client
}

func NewEventHandler(eventRepo *repository.EventRepository, llmClient llm.Client) *EventHandler {
	return &EventHandler{
		eventRepo: eventRepo,
		llmClient: llmClient,
	}
}

func (h *EventHandler) IngestEvent(c *gin.Context) {
	tenant := c.MustGet("tenant").(*models.Tenant)

	var req dtos.IngestEventRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, dtos.ErrorResponse{Error: err.Error()})
		return
	}

	// Validate tenant ID matches
	if req.TenantID != tenant.ID {
		c.JSON(http.StatusForbidden, gin.H{"error": "Tenant ID mismatch"})
		return
	}

	event := &models.Event{
		TenantID:  req.TenantID,
		EventType: req.EventType,
		Timestamp: req.Timestamp,
		Metadata:  req.Metadata,
		Summary:   "Generating summary...", // Placeholder
	}

	// Store event in database
	if err := h.eventRepo.Create(event); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to store event"})
		return
	}

	// Broadcast event to connected WebSocket clients immediately
	BroadcastEvent(tenant.ID, event)
	log.Printf("[Event] Broadcasted new event %s to WebSocket clients", event.ID[:8])

	// Return immediately to client
	c.JSON(http.StatusCreated, event)

	// Generate LLM summary asynchronously
	if h.llmClient != nil {
		go func(evt *models.Event) {
			summary, err := h.llmClient.Summarize(evt)
			if err != nil {
				log.Printf("Failed to generate summary for event %s: %v", evt.ID, err)
				summary = "Summary generation failed"
			}

			// Update event with summary
			evt.Summary = summary
			if err := h.eventRepo.Update(evt); err != nil {
				log.Printf("Failed to update event %s with summary: %v", evt.ID, err)
				return
			}

			// Broadcast updated event with summary to WebSocket clients
			BroadcastEvent(tenant.ID, evt)

			log.Printf("Generated summary: %s", summary)
		}(event)
	}
}

func (h *EventHandler) GetEvents(c *gin.Context) {
	tenant := c.MustGet("tenant").(*models.Tenant)

	params := dtos.EventsQueryParams{
		EventType: c.Query("event_type"),
		Search:    c.Query("search"),
		Cursor:    c.Query("cursor"),
	}

	limit, _ := strconv.Atoi(c.Query("limit"))
	params.Limit = limit

	events, nextCursor, err := h.eventRepo.GetByTenant(tenant.ID, params)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch events"})
		return
	}

	response := gin.H{
		"events": events,
	}
	if nextCursor != "" {
		response["next_cursor"] = nextCursor
	}

	c.JSON(http.StatusOK, response)
}
