package aiclient

import (
	"context"
	"errors"
	"strings"
	"unicode"
)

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
	answer, err := postJSON[Answer](ctx, c, "/internal/knowledge/answer", map[string]any{
		"question": question, "analysis": analysis, "passages": passages, "document_ids": documents,
	})
	if err != nil {
		return Answer{}, err
	}
	if !answer.supportedBy(passages, documents, analysis) {
		return Answer{}, errors.New("AI Core returned invalid document references")
	}
	return answer, nil
}

// Verify references at the API boundary before exposing model output. A
// substring alone could drop a negation, a condition or the subject.
func (a Answer) supportedBy(passages, documents []string, analysis bool) bool {
	if len(a.Claims) > 3 || len(a.Steps) > 6 || (!analysis && len(a.Steps) > 0) {
		return false
	}
	for _, items := range [][]Claim{a.Claims, a.Steps} {
		for _, item := range items {
			if item.Source < 1 || item.Source > len(passages) || !quotedSentence(passages[item.Source-1], item.Text) {
				return false
			}
		}
	}
	if !a.Conflict {
		return true
	}
	if analysis || len(a.Claims) != 2 || len(documents) != len(passages) {
		return false
	}
	first, second := documents[a.Claims[0].Source-1], documents[a.Claims[1].Source-1]
	return first != "" && second != "" && first != second && a.Claims[0].Text != a.Claims[1].Text
}

func quotedSentence(passage, quote string) bool {
	quote = strings.Join(strings.Fields(quote), " ")
	if quote == "" {
		return false
	}
	for line := range strings.SplitSeq(passage, "\n") {
		start := 0
		var previous rune
		for i, r := range line {
			if unicode.IsSpace(r) && strings.ContainsRune(".!?", previous) {
				if sameSentence(line[start:i], quote) {
					return true
				}
				start = i
			}
			previous = r
		}
		if sameSentence(line[start:], quote) {
			return true
		}
	}
	return false
}

func sameSentence(text, quote string) bool {
	sentence := strings.Join(strings.Fields(text), " ")
	return sentence == quote || strings.TrimRight(sentence, ".!?") == quote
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
