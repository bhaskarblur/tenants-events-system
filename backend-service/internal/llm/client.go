package llm

import "virallens/internal/models"

// Client defines the interface for LLM clients
type Client interface {
	Summarize(event *models.Event) (string, error)
}
