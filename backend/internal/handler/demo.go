package handler

import (
	"net/http"

	"github.com/IvanZhutyaev/vector/backend/internal/aiclient"
	"github.com/IvanZhutyaev/vector/backend/internal/response"
)

func DemoScenarios(ai *aiclient.Client) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		scenarios, err := ai.Scenarios(r.Context())
		if err != nil {
			response.Error(w, http.StatusServiceUnavailable, "DEMO_UNAVAILABLE", "Не удалось загрузить примеры. Попробуйте ещё раз.", nil)
			return
		}
		w.Header().Set("Cache-Control", "public, max-age=300")
		response.OK(w, scenarios)
	}
}
