package handler

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"net/mail"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/IvanZhutyaev/vector/backend/internal/middleware"
	"github.com/IvanZhutyaev/vector/backend/internal/service"
)

type AuthHandler struct {
	authService *service.AuthService
}

func NewAuthHandler(authService *service.AuthService) *AuthHandler {
	return &AuthHandler{authService: authService}
}

type registerRequest struct {
	Email     string `json:"email"`
	Password  string `json:"password"`
	FirstName string `json:"first_name"`
	LastName  string `json:"last_name"`
	Role      string `json:"role"`
}

type loginRequest struct {
	Code     string `json:"code"`
	Email    string `json:"email"`
	Password string `json:"password"`
}

func (h *AuthHandler) Register(w http.ResponseWriter, r *http.Request) {
	var req registerRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "INVALID_REQUEST", err.Error(), nil)
		return
	}
	req.Email = strings.TrimSpace(req.Email)
	addr, err := mail.ParseAddress(req.Email)
	if err != nil || addr.Address != req.Email || len(req.Email) > 255 {
		writeError(w, http.StatusBadRequest, "VALIDATION_ERROR", "Укажите корректный адрес электронной почты.", nil)
		return
	}
	if utf8.RuneCountInString(req.Password) < 8 || len(req.Password) > 72 || strings.TrimSpace(req.Password) == "" {
		writeError(w, http.StatusBadRequest, "VALIDATION_ERROR", "Пароль должен содержать не менее 8 символов и занимать до 72 байт.", nil)
		return
	}
	if req.Role == "" {
		req.Role = "customer"
	}

	u, tokens, err := h.authService.Register(r.Context(), req.Email, req.Password, req.FirstName, req.LastName, req.Role)
	if err != nil {
		if errors.Is(err, service.ErrUserAlreadyExists) {
			writeError(w, http.StatusConflict, "EMAIL_EXISTS", err.Error(), nil)
		} else if errors.Is(err, service.ErrInvalidRole) {
			writeError(w, http.StatusBadRequest, "VALIDATION_ERROR", err.Error(), nil)
		} else {
			slog.Error("register failed", "err", err)
			writeError(w, http.StatusInternalServerError, "INTERNAL_ERROR", "registration failed", nil)
		}
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{
		"success": true,
		"data": map[string]any{
			"user": map[string]any{
				"id":    u.ID,
				"email": u.Email,
				"role":  u.Role,
			},
			"tokens": tokens,
		},
		"error": nil,
	})
}

func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	var req loginRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "INVALID_REQUEST", err.Error(), nil)
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()
	u, tokens, err := h.authService.Login(ctx, strings.TrimSpace(req.Email), req.Password, strings.TrimSpace(req.Code))
	if factorError(w, err) {
		return
	}
	if err != nil && !errors.Is(err, service.ErrInvalidCredentials) {
		writeError(w, http.StatusServiceUnavailable, "AUTH_UNAVAILABLE", "", nil)
		return
	}
	if err != nil {
		writeError(w, http.StatusUnauthorized, "INVALID_CREDENTIALS", "Неверная почта или пароль.", nil)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"success": true,
		"data": map[string]any{
			"user": map[string]any{
				"id":    u.ID,
				"email": u.Email,
				"role":  u.Role,
			},
			"tokens": tokens,
		},
		"error": nil,
	})
}

func (h *AuthHandler) Refresh(w http.ResponseWriter, r *http.Request) {
	// Each refresh credential is consumed atomically.
	var req struct {
		RefreshToken string `json:"refresh_token"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "INVALID_REQUEST", err.Error(), nil)
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()
	tokens, err := h.authService.Refresh(ctx, req.RefreshToken)
	if err != nil && !errors.Is(err, service.ErrInvalidRefresh) {
		writeError(w, http.StatusServiceUnavailable, "AUTH_UNAVAILABLE", "", nil)
		return
	}
	if err != nil {
		writeError(w, http.StatusUnauthorized, "INVALID_REFRESH_TOKEN", "Сессия истекла. Войдите снова.", nil)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"success": true,
		"data":    tokens,
		"error":   nil,
	})
}

func (h *AuthHandler) Logout(w http.ResponseWriter, r *http.Request) {
	var req struct {
		RefreshToken string `json:"refresh_token"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "INVALID_REQUEST", err.Error(), nil)
		return
	}
	if err := h.authService.Logout(r.Context(), req.RefreshToken); err != nil {
		writeError(w, http.StatusInternalServerError, "LOGOUT_FAILED", "Не удалось завершить сеанс.", nil)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"success": true,
		"data":    nil,
		"error":   nil,
	})
}

func (h *AuthHandler) Me(w http.ResponseWriter, r *http.Request) {
	userID := r.Context().Value(middleware.UserIDKey).(string)
	u, err := h.authService.GetMe(r.Context(), userID)
	if err != nil {
		writeError(w, http.StatusServiceUnavailable, "AUTH_UNAVAILABLE", "", nil)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"success": true,
		"data": map[string]any{
			"id":         u.ID,
			"email":      u.Email,
			"first_name": u.FirstName,
			"last_name":  u.LastName,
			"role":       u.Role,
			"status":     u.Status,
			"created_at": u.CreatedAt,
			"updated_at": u.UpdatedAt,
		},
		"error": nil,
	})
}

func writeError(w http.ResponseWriter, status int, code, message string, details any) {
	// Server errors can contain database or provider details. Preserve the client-facing code.
	if status >= http.StatusInternalServerError {
		message, details = "Внутренняя ошибка сервера", nil
		if status == http.StatusServiceUnavailable {
			message = "Сервис временно недоступен. Повторите попытку позже."
		}
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(map[string]any{
		"success": false,
		"data":    nil,
		"error": map[string]any{
			"code":    code,
			"message": message,
			"details": details,
		},
	})
}

func factorError(w http.ResponseWriter, err error) bool {
	switch err {
	case service.ErrFactor:
		writeError(w, 403, "FACTOR_REQUIRED", err.Error(), nil)
	case service.ErrFactorLimit:
		writeError(w, 429, "FACTOR_LIMIT", err.Error(), nil)
	case service.ErrFactorSetup:
		writeError(w, 400, "FACTOR_SETUP", err.Error(), nil)
	default:
		return false
	}
	return true
}

func (h *AuthHandler) Factor(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	var req struct{ Action, Password, Code string }
	if json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096)).Decode(&req) != nil {
		writeError(w, 400, "INVALID_REQUEST", "Проверьте параметры.", nil)
		return
	}
	ctx := r.Context()
	result, err := h.authService.ChangeFactor(ctx, ctx.Value(middleware.UserIDKey).(string), ctx.Value(middleware.SessionIDKey).(string), req.Action, req.Password, strings.TrimSpace(req.Code))
	if factorError(w, err) {
		return
	}
	if err != nil {
		writeError(w, 503, "UNAVAILABLE", "Не удалось изменить защиту.", nil)
		return
	}
	writeJSON(w, 200, map[string]any{"success": true, "data": result})
}
