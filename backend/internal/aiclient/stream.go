package aiclient

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

// StreamDiagnosticMessage forwards previews only. A complete final event is
// required before the service can append the exchange to the history.
func (c *Client) StreamDiagnosticMessage(ctx context.Context, input DiagnosticMessageRequest, preview func(string) error) (DiagnosticMessageResponse, error) {
	var empty DiagnosticMessageResponse
	body, err := json.Marshal(input)
	if err != nil {
		return empty, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+"/internal/diagnostics/messages/stream", bytes.NewReader(body))
	if err != nil {
		return empty, err
	}
	c.applyModel(req)
	req.Header.Set("Content-Type", "application/json")
	res, err := send(c.post, req)
	if err != nil {
		return empty, err
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return empty, fmt.Errorf("AI stream: %s", res.Status)
	}
	decoder := json.NewDecoder(io.LimitReader(res.Body, 1<<20))
	for {
		var event struct {
			Type string                    `json:"type"`
			Text string                    `json:"text"`
			Data DiagnosticMessageResponse `json:"data"`
		}
		if err := decoder.Decode(&event); err != nil {
			return empty, fmt.Errorf("incomplete AI stream: %w", err)
		}
		switch event.Type {
		case "preview":
			if err := preview(event.Text); err != nil {
				return empty, err
			}
		case "done":
			if event.Data.Message == "" {
				return empty, fmt.Errorf("empty final message")
			}
			return event.Data, nil
		default:
			return empty, fmt.Errorf("unknown AI stream event")
		}
	}
}
