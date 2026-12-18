package handler

import (
	"errors"
	"net/http"
	"strings"

	"github.com/IvanZhutyaev/vector/backend/internal/middleware"
	"github.com/IvanZhutyaev/vector/backend/internal/repository"
)

type UsersHandler struct {
	users *repository.UserRepository
}

func NewUsersHandler(users *repository.UserRepository) *UsersHandler {
	return &UsersHandler{users: users}
}

func (h *UsersHandler) GetMe(w http.ResponseWriter, r *http.Request) {
	user, err := h.users.GetByID(r.Context(), r.Context().Value(middleware.UserIDKey).(string))
	if err != nil {
		writeError(w, http.StatusServiceUnavailable, "AUTH_UNAVAILABLE", "", nil)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"success": true, "data": user, "error": nil})
}

type updateMeRequest struct {
	FirstName *string `json:"first_name"`
	LastName  *string `json:"last_name"`
}

func (h *UsersHandler) UpdateMe(w http.ResponseWriter, r *http.Request) {
	userID := r.Context().Value(middleware.UserIDKey).(string)
	var req updateMeRequest
	if err := decodeEvidenceJSON(w, r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "INVALID_REQUEST", err.Error(), nil)
		return
	}
	if req.FirstName == nil && req.LastName == nil {
		writeError(w, http.StatusBadRequest, "VALIDATION_ERROR", "first_name or last_name is required", nil)
		return
	}
	user, err := h.users.GetByID(r.Context(), userID)
	if err != nil {
		writeError(w, http.StatusServiceUnavailable, "AUTH_UNAVAILABLE", "", nil)
		return
	}
	if req.FirstName != nil {
		name := strings.TrimSpace(*req.FirstName)
		if len(name) > 100 {
			writeError(w, http.StatusBadRequest, "VALIDATION_ERROR", "first_name must be at most 100 characters", nil)
			return
		}
		user.FirstName = name
	}
	if req.LastName != nil {
		name := strings.TrimSpace(*req.LastName)
		if len(name) > 100 {
			writeError(w, http.StatusBadRequest, "VALIDATION_ERROR", "last_name must be at most 100 characters", nil)
			return
		}
		user.LastName = name
	}
	if err := h.users.UpdateProfile(r.Context(), user); err != nil {
		if errors.Is(err, repository.ErrUserNotFound) {
			writeError(w, http.StatusNotFound, "NOT_FOUND", err.Error(), nil)
		} else {
			writeError(w, http.StatusInternalServerError, "INTERNAL_ERROR", err.Error(), nil)
		}
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"success": true, "data": user, "error": nil})
}
