package aiclient

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"
)

type Health struct {
	Status  string `json:"status"`
	Service string `json:"service"`
}

type Client struct {
	baseURL string
	http    *http.Client
}

func New(baseURL string) *Client {
	return &Client{
		baseURL: strings.TrimRight(baseURL, "/"),
		http:    &http.Client{Timeout: 3 * time.Second},
	}
}

func (c *Client) Health(ctx context.Context) (Health, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.baseURL+"/health", nil)
	if err != nil {
		return Health{}, err
	}

	res, err := c.http.Do(req)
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
