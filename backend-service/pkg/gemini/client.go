package gemini

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
	"virallens/internal/models"
)

// Client represents a Gemini API client
type Client struct {
	apiKey     string
	model      string
	httpClient *http.Client
}

// NewClient creates a new Gemini API client
func NewClient(apiKey, model string) *Client {
	if model == "" {
		model = "gemini-2.0-flash-exp"
	}
	return &Client{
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

// Summarize generates a summary for an event using Gemini API
func (c *Client) Summarize(event *models.Event) (string, error) {
	metadataJSON, _ := json.Marshal(event.Metadata)

	// Create a detailed prompt for better summarization
	prompt := fmt.Sprintf(`You are an event summarization assistant. Generate a concise, actionable summary (max 100 chars) for this event.

Event Details:
- Type: %s
- Timestamp: %s
- Metadata: %s

Guidelines:
1. Start with an action verb
2. Include the most important detail from metadata
3. Keep it under 100 characters
4. Make it human-readable and actionable

Example outputs:
- "User john@example.com signed up via Google OAuth"
- "Payment of $99.00 failed for subscription plan-pro"
- "Order #12345 shipped to San Francisco, CA"

Summary:`, event.EventType, event.Timestamp.Format(time.RFC3339), string(metadataJSON))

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
		return "", err
	}

	// Using configurable Gemini model (default: gemini-2.0-flash-exp)
	url := fmt.Sprintf("https://generativelanguage.googleapis.com/v1beta/models/%s:generateContent?key=%s", c.model, c.apiKey)

	req, err := http.NewRequest("POST", url, bytes.NewBuffer(jsonData))
	if err != nil {
		return "", err
	}

	req.Header.Set("Content-Type", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return "", fmt.Errorf("Gemini API error (status %d): %s", resp.StatusCode, string(body))
	}

	var geminiResp geminiResponse
	if err := json.NewDecoder(resp.Body).Decode(&geminiResp); err != nil {
		return "", err
	}

	if len(geminiResp.Candidates) == 0 || len(geminiResp.Candidates[0].Content.Parts) == 0 {
		return "", fmt.Errorf("no response from Gemini")
	}

	return geminiResp.Candidates[0].Content.Parts[0].Text, nil
}
