package services

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"time"

	"virallens/internal/constants"
	"virallens/internal/models"
)

// SummarizationService handles event summarization using LLM
type SummarizationService struct {
	apiKey     string
	model      string
	httpClient *http.Client
}

// NewSummarizationService creates a new summarization service
func NewSummarizationService(apiKey, model string) *SummarizationService {
	if model == "" {
		model = "gemini-2.5-flash"
	}
	return &SummarizationService{
		apiKey:     apiKey,
		model:      model,
		httpClient: &http.Client{Timeout: 30 * time.Second},
	}
}

type geminiRequest struct {
	Contents []geminiContent `json:"contents"`
}

type geminiContent struct {
	Parts []geminiPart `json:"parts"`
}

type geminiPart struct {
	Text string `json:"text"`
}

type geminiResponse struct {
	Candidates []struct {
		Content geminiContent `json:"content"`
	} `json:"candidates"`
}

// GenerateAndSaveSummary generates a summary for an event and updates the event model
// This is the business logic layer that coordinates summarization
func (s *SummarizationService) GenerateAndSaveSummary(event *models.Event) error {
	if s.apiKey == "" {
		log.Println("Gemini API key not configured, skipping summarization")
		return nil
	}

	summary, err := s.generateSummary(event)
	if err != nil {
		log.Printf("Failed to generate summary for event %s: %v", event.ID, err)
		// Don't fail the event ingestion if summarization fails
		return nil
	}

	event.Summary = summary
	return nil
}

// generateSummary calls the Gemini API to generate a summary
func (s *SummarizationService) generateSummary(event *models.Event) (string, error) {
	metadataJSON, _ := json.Marshal(event.Metadata)

	// Build prompt using system prompt from constants
	prompt := fmt.Sprintf(`%s

Event Details:
- Type: %s
- Timestamp: %s
- Metadata: %s

Summary:`,
		constants.SummarizationSystemPrompt,
		event.EventType,
		event.Timestamp.Format(time.RFC3339),
		string(metadataJSON))

	reqBody := geminiRequest{
		Contents: []geminiContent{
			{
				Parts: []geminiPart{
					{Text: prompt},
				},
			},
		},
	}

	jsonData, err := json.Marshal(reqBody)
	if err != nil {
		return "", fmt.Errorf("failed to marshal request: %w", err)
	}

	// Call Gemini API
	url := fmt.Sprintf("https://generativelanguage.googleapis.com/v1beta/models/%s:generateContent?key=%s",
		s.model, s.apiKey)

	req, err := http.NewRequest("POST", url, bytes.NewBuffer(jsonData))
	if err != nil {
		return "", fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")

	resp, err := s.httpClient.Do(req)
	if err != nil {
		return "", fmt.Errorf("failed to call API: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return "", fmt.Errorf("Gemini API error (status %d): %s", resp.StatusCode, string(body))
	}

	var geminiResp geminiResponse
	if err := json.NewDecoder(resp.Body).Decode(&geminiResp); err != nil {
		return "", fmt.Errorf("failed to decode response: %w", err)
	}

	if len(geminiResp.Candidates) == 0 || len(geminiResp.Candidates[0].Content.Parts) == 0 {
		return "", fmt.Errorf("no response from Gemini")
	}

	return geminiResp.Candidates[0].Content.Parts[0].Text, nil
}

// Summarize provides backward compatibility with the old interface
func (s *SummarizationService) Summarize(event *models.Event) (string, error) {
	return s.generateSummary(event)
}
