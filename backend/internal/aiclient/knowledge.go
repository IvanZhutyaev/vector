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
type Answer struct {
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
func (c *Client) Read(ctx context.Context, question string, analysis bool, passages []string) (Answer, error) {
	return postJSON[Answer](ctx, c, "/internal/knowledge/answer", map[string]any{
		"question": question, "analysis": analysis, "passages": passages,
	})
}
