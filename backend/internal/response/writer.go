package response

import (
	"encoding/json"
	"log/slog"
	"net/http"
	"strings"
)

// APIError describes a single structured error for the public API.
type APIError struct {
	Code    string `json:"code"`
	Message string `json:"message"`
	Details any    `json:"details,omitempty"`
}

// Envelope is the standard wrapper for every /api/v1 response.
type Envelope struct {
	Success bool        `json:"success"`
	Data    any         `json:"data,omitempty"`
	Error   *APIError   `json:"error,omitempty"`
}

func WriteJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

// OK writes a successful response with optional data.
func OK(w http.ResponseWriter, data any) {
	WriteJSON(w, http.StatusOK, Envelope{
		Success: true,
		Data:    data,
	})
}

// internalMarkers — признаки сырых ошибок БД/сети, которые нельзя отдавать клиенту.
var internalMarkers = []string{
	"SQLSTATE", "ERROR:", "pq:", "pgx", "EOF", "connection refused",
	"connection reset", "i/o timeout", "no rows", "violates",
}

func sanitizeMessage(status int, message string) string {
	if status < http.StatusInternalServerError {
		return message
	}
	lower := strings.ToLower(message)
	for _, marker := range internalMarkers {
		if strings.Contains(lower, strings.ToLower(marker)) {
			slog.Warn("internal error details hidden from client", "original", message)
			return "Внутренняя ошибка сервера"
		}
	}
	return message
}

// Error writes a failed response with code, message and optional details.
func Error(w http.ResponseWriter, status int, code, message string, details any) {
	WriteJSON(w, status, Envelope{
		Success: false,
		Data:    nil,
		Error: &APIError{
			Code:    code,
			Message: sanitizeMessage(status, message),
			Details: details,
		},
	})
}