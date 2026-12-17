package aiclient

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestHealthRequiresReadyProvider(t *testing.T) {
	for _, tc := range []struct {
		name, body string
		status     int
		ready      bool
	}{
		{"ready", `{"status":"ok"}`, 200, true},
		{"unhealthy", `{"status":"degraded"}`, 200, false},
		{"malformed", "{", 200, false},
		{"http error", `{"status":"ok"}`, 503, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.Method != "GET" || r.URL.Path != "/health" {
					t.Errorf("unexpected health probe %s %s", r.Method, r.URL.Path)
				}
				w.WriteHeader(tc.status)
				fmt.Fprint(w, tc.body)
			}))
			defer server.Close()
			_, err := New(server.URL + "/").Health(t.Context())
			if (err == nil) != tc.ready {
				t.Fatalf("ready=%t, err=%v", tc.ready, err)
			}
		})
	}
}

func TestDiagnosticStreamStopsBeforeCommit(t *testing.T) {
	canceled := errors.New("preview consumer closed")
	for _, tc := range []struct {
		name, body  string
		status      int
		consumerErr error
	}{
		{"closed", `{"type":"preview","text":"Текст"}{"type":"done","data":{"message":"Финал"}}`, 200, canceled},
		{"protocol error", `{"type":"error","code":"PROVIDER_UNAVAILABLE"}`, 200, nil},
		{"too large", `{"type":"done","data":{"message":"` + strings.Repeat("x", 1<<20) + `"}}`, 200, nil},
		{"unavailable", `{"type":"done","data":{"message":"Финал"}}`, 503, nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(tc.status)
				fmt.Fprint(w, tc.body)
			}))
			defer server.Close()
			msg, err := New(server.URL).StreamDiagnosticMessage(t.Context(), DiagnosticMessageRequest{}, func(string) error { return tc.consumerErr })
			if err == nil || msg.Message != "" || msg.Ready {
				t.Fatalf("failure produced a reply: %+v, %v", msg, err)
			}
			if tc.consumerErr != nil && !errors.Is(err, tc.consumerErr) {
				t.Fatalf("expected consumer error, got %v", err)
			}
		})
	}
}

func TestKnowledgeRejectsMalformedAnswersAndCancellation(t *testing.T) {
	for _, tc := range []struct {
		status int
		body   string
	}{{503, "private provider details"}, {200, `{"claims":[`}} {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(tc.status)
			fmt.Fprint(w, tc.body)
		}))
		client := New(server.URL)
		_, err := client.Read(t.Context(), "Когда?", false, []string{"Завтра"}, []string{"a"})
		server.Close()
		if err == nil || strings.Contains(err.Error(), "private provider details") {
			t.Fatalf("unexpected error: %v", err)
		}
	}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if _, err := New("http://127.0.0.1").Embed(ctx, "запрос"); !errors.Is(err, context.Canceled) {
		t.Fatalf("lost cancellation: %v", err)
	}
}
