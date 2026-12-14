package aiclient

import (
	"context"
	"encoding/json"
)

type CopilotSource struct {
	Kind   string   `json:"kind"`
	ID     string   `json:"id"`
	Title  string   `json:"title"`
	Detail string   `json:"detail"`
	Text   string   `json:"text"`
	Hours  *float64 `json:"hours,omitempty"`
}

type CopilotRequest struct {
	Question  string          `json:"question"`
	Previous  []string        `json:"previous,omitempty"`
	Scope     string          `json:"scope"`
	Months    int             `json:"months"`
	Dashboard json.RawMessage `json:"dashboard,omitempty"`
	Evidence  []CopilotSource `json:"evidence"`
}

type CopilotReply struct {
	Answer
	Sources []CopilotSource `json:"sources"`
	Topic   string          `json:"topic"`
	Search  string          `json:"search"`
	Months  int             `json:"months"`
	Limited bool            `json:"limited"`
}

func (c *Client) Copilot(ctx context.Context, data CopilotRequest) (CopilotReply, error) {
	return postJSON[CopilotReply](ctx, c, "/internal/copilot", data)
}
