package aicomment

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

// DifyClient is a client for the Dify API
type DifyClient struct {
	BaseURL string
	APIKey  string
}

// DifyRequest represents a request to the Dify API
type DifyRequest struct {
	Inputs       map[string]string `json:"inputs"`
	Query        string            `json:"query"`
	ResponseMode string            `json:"response_mode"`
	User         string            `json:"user"`
}

// DifyResponse represents a response from the Dify API
type DifyResponse struct {
	Answer       string                 `json:"answer"`
	ConversationID string               `json:"conversation_id"`
	CreatedAt    json.Number            `json:"created_at"`
	ID           string                 `json:"id"`
	Metadata     map[string]interface{} `json:"metadata"`
}

// NewDifyClient creates a new Dify API client
func NewDifyClient(baseURL, apiKey string) *DifyClient {
	return &DifyClient{
		BaseURL: baseURL,
		APIKey:  apiKey,
	}
}

// GenerateComment generates a comment using the Dify API
func (c *DifyClient) GenerateComment(query, userID string) (string, error) {
	url := fmt.Sprintf("%s/chat-messages", c.BaseURL)
	
	// Create request body
	reqBody := DifyRequest{
		Inputs:       map[string]string{},
		Query:        query,
		ResponseMode: "blocking",
		User:         userID,
	}
	
	// Convert request to JSON
	reqJSON, err := json.Marshal(reqBody)
	if err != nil {
		return "", fmt.Errorf("failed to marshal request: %w", err)
	}
	
	// Create HTTP request
	req, err := http.NewRequest("POST", url, bytes.NewBuffer(reqJSON))
	if err != nil {
		return "", fmt.Errorf("failed to create request: %w", err)
	}
	
	// Set headers
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", fmt.Sprintf("Bearer %s", c.APIKey))
	
	// Send request
	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return "", fmt.Errorf("failed to send request: %w", err)
	}
	defer resp.Body.Close()
	
	// Read response
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("failed to read response: %w", err)
	}
	
	// Check status code
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("unexpected status code: %d, body: %s", resp.StatusCode, string(body))
	}
	
	// Add debug logging
	fmt.Printf("DIFY API Response: %s\n", string(body))
	
	// Parse response
	var difyResp DifyResponse
	if err := json.Unmarshal(body, &difyResp); err != nil {
		return "", fmt.Errorf("failed to unmarshal response: %w", err)
	}
	
	// Add more debug logging
	fmt.Printf("DIFY Response Parsed: answer=%s\n", difyResp.Answer)
	
	return difyResp.Answer, nil
}
