package handler

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/IvanZhutyaev/vector/backend/internal/aiclient"
	"github.com/IvanZhutyaev/vector/backend/internal/repository"
	"github.com/IvanZhutyaev/vector/backend/internal/response"
	"github.com/IvanZhutyaev/vector/backend/internal/service"
)

func requireError(t *testing.T, w *httptest.ResponseRecorder, status int, code string) {
	t.Helper()
	var body response.Envelope
	if w.Code != status || w.Header().Get("Content-Type") != "application/json" || json.Unmarshal(w.Body.Bytes(), &body) != nil ||
		body.Success || body.Error == nil || body.Error.Code != code || body.Error.Message == "" {
		t.Fatalf("want %d %s, got %d %.180s", status, code, w.Code, w.Body.String())
	}
}

func TestRejectInvalidInputsBeforeCallingService(t *testing.T) {
	tasks, pilots, auth := NewTaskHandler(nil), NewPilotHandler(nil), NewAuthHandler(nil)
	for _, tc := range []struct {
		name                     string
		handler                  http.HandlerFunc
		method, path, body, code string
	}{
		{"invalid email", auth.Register, "POST", "/auth/register", `{"email":"invalid"}`, "VALIDATION_ERROR"},
		{"empty password", auth.Register, "POST", "/auth/register", `{"email":"test@example.org","password":"        "}`, "VALIDATION_ERROR"},
		{"zero limit", tasks.List, "GET", "/tasks?limit=0", "", "VALIDATION_ERROR"},
		{"invalid offset", tasks.List, "GET", "/tasks?offset=x", "", "VALIDATION_ERROR"},
		{"unknown field", tasks.Create, "POST", "/tasks", `{"status":"COMPLETED"}`, "INVALID_REQUEST"},
		{"extra object", tasks.Create, "POST", "/tasks", `{} {}`, "INVALID_REQUEST"},
		{"size", tasks.Create, "POST", "/tasks", `{"title":"` + strings.Repeat("x", maxTaskRequestSize) + `"}`, "INVALID_REQUEST"},
		{"empty patch", tasks.UpdateDraft, "PATCH", "/tasks/id", `{}`, "VALIDATION_ERROR"},
		{"invalid amount", pilots.Start, "POST", "/tasks/id/pilot", `{"agreed_amount":"many"}`, "INVALID_REQUEST"},
		{"invalid measurement", pilots.Submit, "POST", "/pilots/id/submit", `{"results":false}`, "INVALID_REQUEST"},
		{"invalid timestamp", pilots.Decide, "POST", "/pilots/id/decision", `{"submitted_at":"yesterday"}`, "INVALID_REQUEST"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			w := httptest.NewRecorder()
			tc.handler(w, httptest.NewRequest(tc.method, tc.path, strings.NewReader(tc.body)))
			requireError(t, w, 400, tc.code)
		})
	}
}

func TestMapWorkflowErrors(t *testing.T) {
	tasks, pilots := NewTaskHandler(nil), NewPilotHandler(nil)
	admin := NewAdminHandler(nil, nil)
	for _, tc := range []struct {
		handler func(http.ResponseWriter, error)
		err     error
		status  int
		code    string
	}{
		{admin.writeError, service.ErrAdminForbidden, 403, "FORBIDDEN"},
		{admin.writeError, service.ModerationError("invalid action"), 400, "VALIDATION_ERROR"},
		{admin.writeError, errors.New("private database detail"), 503, "ADMIN_UNAVAILABLE"},
		{tasks.writeServiceError, service.ErrTaskRoleRequired, 403, "FORBIDDEN"},
		{tasks.writeServiceError, repository.ErrDraftConflict, 409, "DRAFT_CONFLICT"},
		{tasks.writeServiceError, service.ErrTaskNotFound, 404, "NOT_FOUND"},
		{pilots.writeError, repository.ErrPilotForbidden, 403, "FORBIDDEN"},
		{pilots.writeError, repository.ErrPilotState, 409, "INVALID_PILOT_STATE"},
		{pilots.writeError, repository.ErrPilotQuota, 429, "PILOT_QUOTA_EXCEEDED"},
		{pilots.writeError, errors.New("private database detail"), 500, "INTERNAL_ERROR"},
	} {
		w := httptest.NewRecorder()
		tc.handler(w, fmt.Errorf("operation: %w", tc.err))
		requireError(t, w, tc.status, tc.code)
		if strings.Contains(w.Body.String(), "private database detail") {
			t.Error("internal error leaked")
		}
	}
}

func TestHealthEndpoints(t *testing.T) {
	for _, tc := range []struct {
		body         string
		status, want int
	}{
		{`{"status":"ok","service":"ai-core"}`, 200, 200},
		{`{"status":"offline"}`, 200, 503},
		{"private detail", 200, 503},
		{"private detail", 502, 503},
	} {
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.URL.Path != "/health" || r.Header.Get("Authorization") != "" {
				t.Error("unexpected dependency request")
			}
			w.WriteHeader(tc.status)
			fmt.Fprint(w, tc.body)
		}))
		h := NewHealth(aiclient.New(server.URL), nil)
		req := httptest.NewRequest("GET", "/health/dependencies", nil)
		req.Header.Set("Authorization", "Bearer example")
		w := httptest.NewRecorder()
		h.Dependencies(w, req)
		server.Close()
		if w.Code != tc.want || !json.Valid(w.Body.Bytes()) || strings.Contains(w.Body.String(), "private detail") {
			t.Errorf("dependency check: %d %s", w.Code, w.Body)
		}
	}
	h := NewHealth(nil, nil)
	for path, fn := range map[string]http.HandlerFunc{"/health": h.Backend, "/readyz": h.Available, "/health/ready": h.Ready} {
		w := httptest.NewRecorder()
		fn(w, httptest.NewRequest("GET", path, nil))
		want := 503
		if path == "/health" {
			want = 200
		}
		if w.Code != want || !json.Valid(w.Body.Bytes()) {
			t.Errorf("%s: %d", path, w.Code)
		}
	}
}
