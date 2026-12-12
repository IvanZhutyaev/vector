package middleware

import (
	"net/http"
	"regexp"
)

var uuidPattern = regexp.MustCompile(`^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{4}-[0-9a-fA-F]{12}$`)

// idParamNames — path-параметры, которые всегда являются UUID.
// Невалидный UUID иначе уходит в Postgres и возвращается как 500 (22P02).
var idParamNames = []string{
	"id", "taskId", "pilotId", "matchId", "diagnosticId",
	"executorId", "userId", "companyId", "profileId",
}

// ValidateUUIDParams отклоняет запросы с не-UUID значениями в path-параметрах.
// Применять внутри маршрута (после ServeMux), иначе PathValue ещё не заполнен.
func ValidateUUIDParams(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		for _, name := range idParamNames {
			if value := r.PathValue(name); value != "" && !uuidPattern.MatchString(value) {
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(http.StatusBadRequest)
				_, _ = w.Write([]byte(`{"success":false,"data":null,"error":{"code":"VALIDATION_ERROR","message":"invalid identifier","details":null}}`))
				return
			}
		}
		next.ServeHTTP(w, r)
	})
}
