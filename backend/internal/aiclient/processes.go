package aiclient

import "context"

type Operation struct {
	Source   int      `json:"source"`
	Quote    string   `json:"quote"`
	Location string   `json:"location"`
	Action   string   `json:"action"`
	Role     string   `json:"role"`
	Proposal string   `json:"proposal"`
	Owner    string   `json:"owner"`
	Minutes  *float64 `json:"minutes"`
	Target   *float64 `json:"target"`
	Depends  []int    `json:"depends"`
}

type Process struct {
	Name       string      `json:"name"`
	Volume     *int        `json:"volume"`
	Hourly     *float64    `json:"hourly"`
	Conversion *float64    `json:"conversion"`
	Monthly    *float64    `json:"monthly"`
	Upfront    *float64    `json:"upfront"`
	Steps      []Operation `json:"steps"`
}

type Discovery struct {
	ModelTiming
	Provider  string    `json:"provider"`
	Processes []Process `json:"processes"`
	Blocked   int       `json:"blocked"`
	Omitted   int       `json:"omitted"`
	Assisted  int       `json:"assisted"`
	Total     int       `json:"total"`
	Version   int       `json:"version"`
}

func (c *Client) Discover(ctx context.Context, texts []string) (Discovery, error) {
	return postJSON[Discovery](ctx, c, "/internal/knowledge/processes", map[string]any{"passages": texts})
}
