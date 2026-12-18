package aiclient

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
)

// Only these fields may cross the public demo boundary.
type Scenario struct {
	Keywords  []string `json:"keywords,omitempty"`
	ID        string   `json:"id"`
	Label     string   `json:"label"`
	Operation string   `json:"operation"`
	Problem   string   `json:"problem"`
	Title     string   `json:"title"`
	Solution  string   `json:"solution"`
	Risk      string   `json:"risk"`
	Safeguard string   `json:"safeguard"`
	Metric    string   `json:"metric"`
	Skills    []string `json:"skills"`
	Steps     []string `json:"steps"`
	Volume    int      `json:"volume"`
	Minutes   int      `json:"minutes"`
	Reduction int      `json:"reduction"`
}

func (c *Client) Scenarios(ctx context.Context) ([]Scenario, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.baseURL+"/internal/demo/scenarios", nil)
	if err != nil {
		return nil, err
	}
	res, err := send(c.http, req)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("demo: %s", res.Status)
	}
	var items []Scenario
	if err := json.NewDecoder(io.LimitReader(res.Body, 128<<10)).Decode(&items); err != nil {
		return nil, err
	}
	if len(items) == 0 {
		return nil, errors.New("empty demo catalog")
	}
	seen := map[string]bool{}
	for _, s := range items {
		if s.ID == "" || seen[s.ID] || s.Label == "" || s.Operation == "" ||
			s.Problem == "" || s.Title == "" || s.Solution == "" || s.Risk == "" || s.Safeguard == "" || s.Metric == "" ||
			len(s.Steps) == 0 || len(s.Skills) == 0 || s.Volume < 10 || s.Volume%10 != 0 || s.Volume > 5000 ||
			s.Minutes < 1 || s.Minutes > 60 || s.Reduction < 0 || s.Reduction > 100 {
			return nil, errors.New("invalid demo scenario")
		}
		seen[s.ID] = true
	}
	return items, nil
}
