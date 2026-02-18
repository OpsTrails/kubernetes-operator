// Package client provides an HTTP client for the OpsTrails API.
package client

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

// Client is an HTTP client for the OpsTrails event ingestion API.
type Client struct {
	apiKey  string
	baseURL string
	http    *http.Client
}

// Event represents a CloudEvent to send to OpsTrails.
type Event struct {
	SpecVersion string                 `json:"specversion"`
	Type        string                 `json:"type"`
	Source      string                 `json:"source"`
	Time        string                 `json:"time"`
	Subject     string                 `json:"subject,omitempty"`
	Severity    string                 `json:"severity,omitempty"`
	Version     string                 `json:"version,omitempty"`
	Data        map[string]interface{} `json:"data,omitempty"`
}

// EventResponse is the API response after creating an event.
type EventResponse struct {
	ID     string `json:"id"`
	Type   string `json:"type"`
	Source string `json:"source"`
	Time   string `json:"time"`
}

type apiResponse struct {
	Success bool          `json:"success"`
	Data    EventResponse `json:"data"`
	Error   string        `json:"error"`
	Code    string        `json:"code"`
}

// New creates a new OpsTrails API client.
func New(apiKey, baseURL string) *Client {
	if baseURL == "" {
		baseURL = "https://api.opstrails.dev"
	}
	return &Client{
		apiKey:  apiKey,
		baseURL: baseURL,
		http: &http.Client{
			Timeout: 30 * time.Second,
		},
	}
}

// TrackEvent sends a CloudEvent to the OpsTrails API.
func (c *Client) TrackEvent(ctx context.Context, event Event) (*EventResponse, error) {
	event.SpecVersion = "1.0"
	if event.Time == "" {
		event.Time = "NOW"
	}

	body, err := json.Marshal(event)
	if err != nil {
		return nil, fmt.Errorf("marshal event: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+"/api/v1/events", bytes.NewReader(body))
	if err != nil {
		return nil, fmt.Errorf("create request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+c.apiKey)

	resp, err := c.http.Do(req)
	if err != nil {
		return nil, fmt.Errorf("send request: %w", err)
	}
	defer resp.Body.Close()

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("read response: %w", err)
	}

	var apiResp apiResponse
	if err := json.Unmarshal(respBody, &apiResp); err != nil {
		return nil, fmt.Errorf("parse response: %w", err)
	}

	if !apiResp.Success {
		return nil, fmt.Errorf("API error [%s]: %s", apiResp.Code, apiResp.Error)
	}

	return &apiResp.Data, nil
}
