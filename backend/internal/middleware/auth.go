package middleware

import (
	"context"
	"net/http"
	"strings"
	"time"

	"github.com/IvanZhutyaev/vector/backend/internal/response"
	"github.com/golang-jwt/jwt/v5"
)

type contextKey string

const UserIDKey contextKey = "user_id"
const SessionIDKey contextKey = "session_id"

type accessClaims struct {
	jwt.RegisteredClaims
	SessionID string `json:"sid"`
}

func unauthorized(w http.ResponseWriter) {
	w.Header().Set("WWW-Authenticate", "Bearer")
	response.Error(w, http.StatusUnauthorized, "UNAUTHORIZED", "Требуется действующая сессия.", nil)
}

func Auth(jwtSecret []byte, active func(context.Context, string, string) (bool, error)) func(http.Handler) http.Handler {
	parser := jwt.NewParser(jwt.WithValidMethods([]string{"HS256"}), jwt.WithExpirationRequired(), jwt.WithIssuedAt())
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			scheme, raw, ok := strings.Cut(r.Header.Get("Authorization"), " ")
			if len(r.Header.Values("Authorization")) != 1 || !ok || !strings.EqualFold(scheme, "Bearer") || len(jwtSecret) == 0 {
				unauthorized(w)
				return
			}
			var claims accessClaims
			token, err := parser.ParseWithClaims(raw, &claims, func(*jwt.Token) (any, error) { return jwtSecret, nil })
			if err != nil || !token.Valid || !uuidPattern.MatchString(claims.Subject) || !uuidPattern.MatchString(claims.SessionID) {
				unauthorized(w)
				return
			}

			lookup, cancel := context.WithTimeout(r.Context(), 2*time.Second)
			valid, err := active(lookup, claims.SessionID, claims.Subject)
			cancel()
			if err != nil {
				response.Error(w, http.StatusServiceUnavailable, "AUTH_UNAVAILABLE", "Сервис временно недоступен.", nil)
				return
			}
			if !valid {
				unauthorized(w)
				return
			}
			ctx := context.WithValue(r.Context(), UserIDKey, claims.Subject)
			ctx = context.WithValue(ctx, SessionIDKey, claims.SessionID)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}
