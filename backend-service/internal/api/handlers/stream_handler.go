package handlers

import (
	"encoding/json"
	"fmt"
	"log"
	"time"
	"virallens/internal/api/dtos"
	"virallens/internal/models"
	"virallens/internal/repository"

	"github.com/gin-gonic/gin"
)

type StreamHandler struct {
	eventRepo *repository.EventRepository
}

func NewStreamHandler(eventRepo *repository.EventRepository) *StreamHandler {
	return &StreamHandler{eventRepo: eventRepo}
}

// StreamEvents streams events using Server-Sent Events (SSE) by polling database
func (h *StreamHandler) StreamEvents(c *gin.Context) {
	tenant := c.MustGet("tenant").(*models.Tenant)

	// Set headers for SSE
	c.Writer.Header().Set("Content-Type", "text/event-stream")
	c.Writer.Header().Set("Cache-Control", "no-cache")
	c.Writer.Header().Set("Connection", "keep-alive")
	c.Writer.Header().Set("Access-Control-Allow-Origin", "*")

	ctx := c.Request.Context()

	// Create ticker for database polling (every 3 seconds)
	pollTicker := time.NewTicker(3 * time.Second)
	defer pollTicker.Stop()

	// Create ticker for 30-second keepalive ping
	pingTicker := time.NewTicker(30 * time.Second)
	defer pingTicker.Stop()

	// Track last seen timestamp to avoid duplicate events
	var lastSeenTime time.Time

	// Initial fetch
	events, _, err := h.eventRepo.GetByTenant(tenant.ID, dtos.EventsQueryParams{
		Limit: 10,
	})
	if err == nil && len(events) > 0 {
		lastSeenTime = events[0].CreatedAt
		// Send initial batch
		for _, event := range events {
			eventJSON, _ := json.Marshal(event)
			fmt.Fprintf(c.Writer, "data: %s\n\n", eventJSON)
		}
		c.Writer.Flush()
	}

	log.Printf("[SSE] Client connected for tenant %s", tenant.ID)

	// Poll database for new events
	for {
		select {
		case <-ctx.Done():
			log.Printf("[SSE] Client disconnected for tenant %s", tenant.ID)
			return
		case <-pingTicker.C:
			// Send ping comment to keep connection alive
			fmt.Fprintf(c.Writer, ": ping\n\n")
			c.Writer.Flush()
		case <-pollTicker.C:
			// Fetch latest events from database
			events, _, err := h.eventRepo.GetByTenant(tenant.ID, dtos.EventsQueryParams{
				Limit: 50, // Fetch up to 50 new events per poll
			})
			if err != nil {
				log.Printf("[SSE] Failed to fetch events: %v", err)
				continue
			}

			// Send only new events (created after last seen time)
			newEventsSent := 0
			for _, event := range events {
				if event.CreatedAt.After(lastSeenTime) {
					eventJSON, err := json.Marshal(event)
					if err != nil {
						log.Printf("[SSE] Failed to marshal event: %v", err)
						continue
					}

					// Send SSE message
					fmt.Fprintf(c.Writer, "data: %s\n\n", eventJSON)
					newEventsSent++

					// Update last seen time
					if event.CreatedAt.After(lastSeenTime) {
						lastSeenTime = event.CreatedAt
					}
				}
			}

			if newEventsSent > 0 {
				c.Writer.Flush()
				log.Printf("[SSE] Sent %d new events to tenant %s", newEventsSent, tenant.ID)
			}
		}
	}
}
