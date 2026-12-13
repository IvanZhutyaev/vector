package aiclient

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestDiagnosticMessage(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/internal/diagnostics/messages" {
			t.Fatalf("unexpected path: %s", r.URL.Path)
		}
		if r.Method != http.MethodPost {
			t.Fatalf("unexpected method: %s", r.Method)
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"message": "Уточните объем обращений",
			"missing": []string{"Объем обращений"},
			"ready":   false,
			"source":  "demo",
			"demo":    true,
		})
	}))
	defer server.Close()

	client := New(server.URL)
	response, err := client.DiagnosticMessage(context.Background(), DiagnosticMessageRequest{
		DiagnosticID: "diagnostic-1",
		Message:      "Нужно автоматизировать отзывы",
	})
	if err != nil {
		t.Fatalf("DiagnosticMessage failed: %v", err)
	}
	if response.Message == "" || !response.Demo {
		t.Fatalf("unexpected response: %+v", response)
	}
}

func TestDiagnosticComplete(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"result":     json.RawMessage(`{"company_summary":"Demo"}`),
			"task_draft": json.RawMessage(`{"title":"Demo task"}`),
			"source":     "demo",
			"demo":       true,
		})
	}))
	defer server.Close()

	client := New(server.URL)
	response, err := client.DiagnosticComplete(context.Background(), DiagnosticCompleteRequest{
		DiagnosticID: "diagnostic-1",
	})
	if err != nil {
		t.Fatalf("DiagnosticComplete failed: %v", err)
	}
	if len(response.Result) == 0 || len(response.TaskDraft) == 0 {
		t.Fatal("complete response did not contain result and task draft")
	}
}

func TestStreamDiagnosticMessage(t *testing.T) {
	for _, tc := range []struct {
		name, end string
		wantErr   bool
	}{
		{"complete", `{"type":"done","data":{"message":"Что улучшить?"}}`, false},
		{"interrupted", "", true},
		{"empty", `{"type":"done","data":{}}`, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.URL.Path != "/internal/diagnostics/messages/stream" {
					t.Error(r.URL.Path)
				}
				w.Header().Set("Content-Type", "application/x-ndjson")
				_, _ = w.Write([]byte(`{"type":"preview","text":"Что"}` + "\n"))
				w.(http.Flusher).Flush()
				_, _ = w.Write([]byte(tc.end))
			}))
			defer server.Close()
			var preview string
			result, err := New(server.URL).StreamDiagnosticMessage(context.Background(), DiagnosticMessageRequest{}, func(text string) error { preview = text; return nil })
			if preview != "Что" || (err != nil) != tc.wantErr || (!tc.wantErr && result.Message != "Что улучшить?") {
				t.Fatalf("preview %q, final %q, error %v", preview, result.Message, err)
			}
		})
	}
}
