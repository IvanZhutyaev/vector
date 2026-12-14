package aiclient

import "context"

type Part struct {
	Location string `json:"location"`
	Text     string `json:"text"`
}
type Chunk struct {
	Part
	Vector []float32 `json:"vector"`
}
type Index struct {
	Encoder string  `json:"encoder"`
	Chunks  []Chunk `json:"chunks"`
	Error   string  `json:"error"`
}
type Vector struct {
	Encoder string    `json:"encoder"`
	Values  []float32 `json:"vector"`
}
type Claim struct {
	Text   string `json:"text"`
	Source int    `json:"source"`
}
type ModelTiming struct {
	Model     string  `json:"model,omitempty"`
	LatencyMs float64 `json:"latency_ms,omitempty"`
}
type Answer struct {
	Conflict bool `json:"conflict,omitempty"`
	ModelTiming
	Provider string  `json:"provider"`
	Claims   []Claim `json:"claims"`
	Steps    []Claim `json:"steps"`
}

func (c *Client) Index(ctx context.Context, parts []Part) (Index, error) {
	return postJSON[Index](ctx, c, "/internal/knowledge/index", map[string]any{"parts": parts})
}
func (c *Client) Embed(ctx context.Context, question string) (Vector, error) {
	return postJSON[Vector](ctx, c, "/internal/knowledge/query", map[string]any{"question": question})
}
func (c *Client) Read(ctx context.Context, question string, analysis bool, passages, documents []string) (Answer, error) {
	return postJSON[Answer](ctx, c, "/internal/knowledge/answer", map[string]any{
		"question": question, "analysis": analysis, "passages": passages, "document_ids": documents,
	})
}

type AuditItem struct {
	Source   int      `json:"source"`
	Quote    string   `json:"quote"`
	Location string   `json:"location"`
	Label    string   `json:"label"`
	Signal   string   `json:"signal"`
	Volume   *int     `json:"volume"`
	Minutes  *float64 `json:"minutes"`
	Target   *float64 `json:"target"`
	Action   string   `json:"action"`
	Check    string   `json:"check"`
	Provider string   `json:"provider"`
}

type Audit struct {
	ModelTiming
	Items   []AuditItem `json:"items"`
	Found   int         `json:"found"`
	Blocked int         `json:"blocked"`
	Total   int         `json:"total"`
}

func (c *Client) Audit(ctx context.Context, texts []string) (Audit, error) {
	return postJSON[Audit](ctx, c, "/internal/knowledge/audit", map[string]any{"passages": texts})
}
