package aiclient

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"sync/atomic"
	"time"

	"github.com/IvanZhutyaev/vector/backend/internal/requestid"
)

type Health struct {
	Status  string `json:"status"`
	Service string `json:"service"`
}

type Client struct {
	selection atomic.Pointer[string]
	baseURL   string
	http      *http.Client
	post      *http.Client
}

type DiagnosticMessageRequest struct {
	DiagnosticID string `json:"diagnostic_id"`
	Company      any    `json:"company,omitempty"`
	Messages     []any  `json:"messages,omitempty"`
	Message      string `json:"message"`
}

type AIUsage struct {
	Source           string  `json:"source"`
	Model            string  `json:"model"`
	Kind             string  `json:"kind"`
	Calls            int     `json:"calls"`
	LatencyMs        float64 `json:"latency_ms"`
	PromptTokens     *int    `json:"prompt_tokens"`
	CompletionTokens *int    `json:"completion_tokens"`
	TotalTokens      *int    `json:"total_tokens"`
}

type DiagnosticMessageResponse struct {
	Message string   `json:"message"`
	Missing []string `json:"missing,omitempty"`
	Ready   bool     `json:"ready"`
	Source  string   `json:"source"`
	Demo    bool     `json:"demo"`
	Usage   *AIUsage `json:"usage,omitempty"`
}

type DiagnosticCompleteRequest struct {
	DiagnosticID string `json:"diagnostic_id"`
	Company      any    `json:"company,omitempty"`
	Messages     []any  `json:"messages,omitempty"`
}

type DiagnosticCompleteResponse struct {
	Result    json.RawMessage `json:"result"`
	TaskDraft json.RawMessage `json:"task_draft"`
	Source    string          `json:"source"`
	Demo      bool            `json:"demo"`
	Usage     *AIUsage        `json:"usage,omitempty"`
}

func New(baseURL string) *Client {
	return &Client{
		baseURL: strings.TrimRight(baseURL, "/"),
		http:    &http.Client{Timeout: 3 * time.Second},
		post:    &http.Client{Timeout: 90 * time.Second},
	}
}

func (c *Client) Health(ctx context.Context) (Health, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.baseURL+"/health", nil)
	if err != nil {
		return Health{}, err
	}

	res, err := send(c.http, req)
	if err != nil {
		return Health{}, err
	}
	defer res.Body.Close()

	if res.StatusCode != http.StatusOK {
		return Health{}, fmt.Errorf("ai core returned %s", res.Status)
	}

	var health Health
	if err := json.NewDecoder(res.Body).Decode(&health); err != nil {
		return Health{}, fmt.Errorf("ai core returned an unreadable body: %w", err)
	}
	if health.Status != "ok" {
		return Health{}, fmt.Errorf("ai core status is %q", health.Status)
	}
	return health, nil
}

func (c *Client) DiagnosticMessage(ctx context.Context, req DiagnosticMessageRequest) (DiagnosticMessageResponse, error) {
	return postJSON[DiagnosticMessageResponse](ctx, c, "/internal/diagnostics/messages", req)
}

func (c *Client) DiagnosticComplete(ctx context.Context, req DiagnosticCompleteRequest) (DiagnosticCompleteResponse, error) {
	return postJSON[DiagnosticCompleteResponse](ctx, c, "/internal/diagnostics/complete", req)
}

type MatchExplainRequest struct {
	Context string `json:"context"`
}

type MatchExplainResponse struct {
	Explanation string   `json:"explanation"`
	Source      string   `json:"source"`
	Demo        bool     `json:"demo"`
	Usage       *AIUsage `json:"usage,omitempty"`
}

func (c *Client) MatchExplain(ctx context.Context, req MatchExplainRequest) (MatchExplainResponse, error) {
	return postJSON[MatchExplainResponse](ctx, c, "/internal/match-explain", req)
}

func postJSON[T any](ctx context.Context, c *Client, path string, body any) (T, error) {
	var result T
	payload, err := json.Marshal(body)
	if err != nil {
		return result, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+path, strings.NewReader(string(payload)))
	if err != nil {
		return result, err
	}
	c.applyModel(req)
	req.Header.Set("Content-Type", "application/json")
	res, err := send(c.post, req)
	if err != nil {
		return result, err
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return result, fmt.Errorf("ai core returned %s", res.Status)
	}
	if err := json.NewDecoder(res.Body).Decode(&result); err != nil {
		return result, fmt.Errorf("ai core returned an unreadable body: %w", err)
	}
	return result, nil
}

func send(client *http.Client, req *http.Request) (*http.Response, error) {
	if id := requestid.From(req.Context()); id != "" {
		req.Header.Set(requestid.Header, id)
	}
	return client.Do(req)
}
