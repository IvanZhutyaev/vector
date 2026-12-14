package aiclient

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestModelSelection(t *testing.T) {
	ctx := context.Background()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/internal/models" {
			json.NewEncoder(w).Encode(Catalog{Mode: "local", Automatic: "qwen3.5-2b", Models: []string{"qwen3.5-2b", "qwen3.5-4b"}})
			return
		}
		model := r.Header.Get("X-Vector-Model")
		if model != "qwen3.5-4b" {
			t.Errorf("unexpected model %q for %s", model, r.URL.Path)
		}
		if r.URL.Path == "/internal/diagnostics/messages/stream" {
			w.Write([]byte(`{"type":"done","data":{"message":"ok"}}`))
			return
		}
		json.NewEncoder(w).Encode(Answer{Provider: "local", ModelTiming: ModelTiming{Model: model, LatencyMs: 100}})
	}))
	defer server.Close()
	c := New(server.URL)
	if _, err := c.Select(ctx, "qwen3.5-4b"); err != nil {
		t.Fatal(err)
	}
	if _, err := c.Select(ctx, "unlisted"); !errors.Is(err, ErrInvalidModel) {
		t.Fatal(err)
	}
	answer, err := c.Read(ctx, "query", false, []string{"document"}, []string{"doc"})
	if err != nil || answer.Model != "qwen3.5-4b" || answer.LatencyMs != 100 {
		t.Fatal(answer, err)
	}
	if _, err := c.StreamDiagnosticMessage(ctx, DiagnosticMessageRequest{}, func(string) error { return nil }); err != nil {
		t.Fatal(err)
	}
	current, err := c.Select(ctx, "auto")
	if err != nil || current.Active != "qwen3.5-2b" {
		t.Fatal(current, err)
	}
}

func TestConfiguredProviderLocked(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		json.NewEncoder(w).Encode(Catalog{Mode: "configured", Active: "GigaChat"})
	}))
	defer server.Close()
	if _, err := New(server.URL).Select(context.Background(), "auto"); !errors.Is(err, ErrInvalidModel) {
		t.Fatal(err)
	}
}
