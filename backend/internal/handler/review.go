package handler

import (
	"errors"
	"net/http"

	"github.com/IvanZhutyaev/vector/backend/internal/middleware"
	"github.com/IvanZhutyaev/vector/backend/internal/model"
	"github.com/IvanZhutyaev/vector/backend/internal/repository"
	"github.com/IvanZhutyaev/vector/backend/internal/service"
)

type ReviewHandler struct {
	service *service.ReviewService
}

func NewReviewHandler(reviewService *service.ReviewService) *ReviewHandler {
	return &ReviewHandler{service: reviewService}
}

func (h *ReviewHandler) Create(w http.ResponseWriter, r *http.Request) {
	var input model.CreateReviewInput
	if err := decodeEvidenceJSON(w, r, &input); err != nil {
		writeError(w, http.StatusBadRequest, "INVALID_REQUEST", err.Error(), nil)
		return
	}
	review, err := h.service.Create(
		r.Context(),
		r.Context().Value(middleware.UserIDKey).(string),
		r.PathValue("pilotId"),
		input,
	)
	if err != nil {
		h.writeError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{"success": true, "data": review, "error": nil})
}

func (h *ReviewHandler) ListForExecutor(w http.ResponseWriter, r *http.Request) {
	limit, offset := pageParams(r)
	list, err := h.service.ListForExecutor(r.Context(), r.PathValue("id"), limit, offset)
	if err != nil {
		h.writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"success": true, "data": list, "error": nil})
}

func (h *ReviewHandler) ListMine(w http.ResponseWriter, r *http.Request) {
	limit, offset := pageParams(r)
	list, err := h.service.ListMine(
		r.Context(),
		r.Context().Value(middleware.UserIDKey).(string),
		limit, offset,
	)
	if err != nil {
		h.writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"success": true, "data": list, "error": nil})
}

func (h *ReviewHandler) writeError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, repository.ErrPilotNotFound), errors.Is(err, repository.ErrExecutorNotFound):
		writeError(w, http.StatusNotFound, "NOT_FOUND", err.Error(), nil)
	case errors.Is(err, repository.ErrReviewForbidden):
		writeError(w, http.StatusForbidden, "FORBIDDEN", err.Error(), nil)
	case errors.Is(err, repository.ErrReviewState):
		writeError(w, http.StatusConflict, "INVALID_REVIEW_STATE", err.Error(), nil)
	case errors.Is(err, repository.ErrReviewExists):
		writeError(w, http.StatusConflict, "REVIEW_EXISTS", err.Error(), nil)
	case errors.Is(err, repository.ErrReviewInvalid), errors.Is(err, service.ErrReviewInvalid):
		writeError(w, http.StatusBadRequest, "VALIDATION_ERROR", err.Error(), nil)
	default:
		writeError(w, http.StatusInternalServerError, "INTERNAL_ERROR", err.Error(), nil)
	}
}
