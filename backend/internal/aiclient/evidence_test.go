package aiclient

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestDocumentResponses(t *testing.T) {
	const a = "Банк не платит без акта."
	const b = "Банк платит за 5 дней после приёмки."
	passages := []string{"Тариф 2.5 рубля. " + a, b + "\nДругой пункт"}
	yes, no := Claim{Text: b, Source: 2}, Claim{Text: a, Source: 1}
	for _, tc := range []struct {
		name                      string
		claims, steps             []Claim
		conflict, analysis, valid bool
	}{
		{"both", []Claim{yes, no}, nil, true, false, true},
		{"wrong document", []Claim{{Text: a, Source: 2}}, nil, false, false, false},
		{"negative index", []Claim{{Text: b, Source: -1}}, nil, false, false, false},
		{"missing source", []Claim{{Text: a, Source: 3}}, nil, false, false, false},
		{"removed condition", []Claim{{Text: "Банк платит за 5 дней", Source: 2}}, nil, false, false, false},
		{"truncated subject", []Claim{{Text: "платит без акта.", Source: 1}}, nil, false, false, false},
		{"one-sided conflict", []Claim{no}, nil, true, false, false},
		{"same document", []Claim{no, {Text: "Тариф 2.5 рубля.", Source: 1}}, nil, true, false, false},
		{"step for direct question", nil, []Claim{yes}, false, false, false},
		{"step during analysis", nil, []Claim{yes}, false, true, true},
		{"invented step", nil, []Claim{{Text: "Нет такого", Source: 1}}, false, true, false},
		{"blank", []Claim{{Text: " ", Source: 1}}, nil, false, false, false},
		{"abstain", nil, nil, false, false, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				_ = json.NewEncoder(w).Encode(Answer{Provider: "local", Claims: tc.claims, Steps: tc.steps, Conflict: tc.conflict})
			}))
			defer server.Close()
			result, err := New(server.URL).Read(t.Context(), "Когда?", tc.analysis, passages, []string{"a", "b"})
			if (err == nil) != tc.valid || (!tc.valid && (len(result.Claims) > 0 || len(result.Steps) > 0)) {
				t.Fatalf("answer=%v err=%v", result, err)
			}
		})
	}
}
