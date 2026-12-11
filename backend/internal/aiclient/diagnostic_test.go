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
