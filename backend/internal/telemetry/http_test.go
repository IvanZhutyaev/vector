package telemetry

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/IvanZhutyaev/vector/backend/internal/aiclient"
	"github.com/IvanZhutyaev/vector/backend/internal/requestid"
)

func scrape(t *testing.T, o *Observer) string {
	t.Helper()
	w := httptest.NewRecorder()
	o.Handler().ServeHTTP(w, httptest.NewRequest("GET", "/metrics", nil))
	if w.Code != 200 {
		t.Fatal(w.Code)
	}
	return w.Body.String()
}

func TestRequestPrivacy(t *testing.T) {
	var logs bytes.Buffer
	logger := Logger(&logs)
	logger.Error("database", "err", errors.New("private connection string"))
	o := New(logger)
	ai := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "" {
			t.Error("forwarded bearer token")
		}
		fmt.Fprintf(w, `{"status":"ok","service":%q}`, r.Header.Get(requestid.Header))
	}))
	defer ai.Close()
	mux := http.NewServeMux()
	mux.HandleFunc("GET /items/{id}", func(w http.ResponseWriter, r *http.Request) {
		result, err := aiclient.New(ai.URL).Health(r.Context())
		if err != nil || result.Service == "" || result.Service != w.Header().Get(requestid.Header) {
			t.Error("request ID not propagated", err)
		}
		w.WriteHeader(403)
		w.WriteHeader(200)
	})
	for _, path := range []string{"/items/private?search=private", "/private", "/private/../private"} {
		req := httptest.NewRequest("GET", path, strings.NewReader("private body"))
		req.Header.Set("Authorization", "Bearer private")
		req.Header.Set(requestid.Header, "private")
		w := httptest.NewRecorder()
		o.Wrap(mux).ServeHTTP(w, req)
		if id := w.Header().Get(requestid.Header); id == "" || id == "private" || !strings.Contains(logs.String(), id) {
			t.Fatal("missing server request ID")
		}
	}
	o.Probe("ai", func(ctx context.Context) bool { _, ok := ctx.Deadline(); return ok })
	o.Probe("postgres", func(context.Context) bool { return false })
	metrics := scrape(t, o)
	for _, expected := range []string{
		`vector_http_requests_total{route="GET /items/{id}",status="403"} 1`,
		`vector_http_request_duration_seconds_count{route="GET /items/{id}"} 1`,
		`vector_dependency_up{dependency="ai"} 1`,
		`vector_dependency_up{dependency="postgres"} 0`,
		"vector_http_in_flight 0",
	} {
		if !strings.Contains(metrics, expected) {
			t.Errorf("missing %s", expected)
		}
	}
	if strings.Contains(metrics+logs.String(), "private") || !strings.Contains(logs.String(), "error_type") {
		t.Fatal("unsafe telemetry")
	}
	for _, line := range bytes.Split(bytes.TrimSpace(logs.Bytes()), []byte("\n")) {
		if !json.Valid(line) {
			t.Fatal("invalid log record")
		}
	}
}

func TestRecoveryAndStreaming(t *testing.T) {
	var logs bytes.Buffer
	o := New(Logger(&logs))
	wrapped := o.Wrap(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/stream" {
			_, _ = w.Write([]byte("preview\n"))
			if err := http.NewResponseController(w).Flush(); err != nil {
				t.Error(err)
			}
		}
		panic("private")
	}))
	w := httptest.NewRecorder()
	wrapped.ServeHTTP(w, httptest.NewRequest("GET", "/", nil))
	if w.Code != 500 || !json.Valid(w.Body.Bytes()) || strings.Contains(w.Body.String(), "private") {
		t.Fatal("unsafe response")
	}
	w = httptest.NewRecorder()
	func() {
		defer func() {
			if recover() != http.ErrAbortHandler {
				t.Error("expected interrupted stream")
			}
		}()
		wrapped.ServeHTTP(w, httptest.NewRequest("GET", "/stream", nil))
	}()
	if !w.Flushed || w.Body.String() != "preview\n" || strings.Contains(logs.String(), "private") {
		t.Fatal("corrupt stream or log")
	}
	if !strings.Contains(scrape(t, o), "vector_http_panics_total 2") {
		t.Fatal("panic count")
	}
}
