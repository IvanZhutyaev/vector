package middleware

import (
	"context"

	"net/http"
	"strings"

	"github.com/golang-jwt/jwt/v5"
)

type contextKey string

const UserIDKey contextKey = "user_id"
const SessionIDKey contextKey = "session_id"

func Auth(jwtSecret []byte, active func(context.Context, string, string) (bool, error)) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			authHeader := r.Header.Get("Authorization")
			if authHeader == "" {
				http.Error(w, `{"success":false,"error":{"code":"UNAUTHORIZED","message":"missing authorization header"}}`, http.StatusUnauthorized)
				return
			}

			parts := strings.SplitN(authHeader, " ", 2)
			if len(parts) != 2 || parts[0] != "Bearer" {
				http.Error(w, `{"success":false,"error":{"code":"UNAUTHORIZED","message":"invalid authorization header"}}`, http.StatusUnauthorized)
				return
			}

			token, err := jwt.Parse(parts[1], func(*jwt.Token) (any, error) { return jwtSecret, nil },
				jwt.WithValidMethods([]string{"HS256"}), jwt.WithExpirationRequired())
			if err != nil || !token.Valid {
				http.Error(w, `{"success":false,"error":{"code":"UNAUTHORIZED","message":"invalid token"}}`, http.StatusUnauthorized)
				return
			}

			claims, ok := token.Claims.(jwt.MapClaims)
			if !ok {
				http.Error(w, `{"success":false,"error":{"code":"UNAUTHORIZED","message":"invalid claims"}}`, http.StatusUnauthorized)
				return
			}

			userID, ok := claims["sub"].(string)
			if !ok {
				http.Error(w, `{"success":false,"error":{"code":"UNAUTHORIZED","message":"missing subject"}}`, http.StatusUnauthorized)
				return
			}

			sid, _ := claims["sid"].(string)
			if !uuidPattern.MatchString(sid) || !uuidPattern.MatchString(userID) {
				http.Error(w, "invalid session", http.StatusUnauthorized)
				return
			}
			valid, err := active(r.Context(), sid, userID)
			if err != nil {
				http.Error(w, "session service unavailable", http.StatusServiceUnavailable)
				return
			}
			if !valid {
				http.Error(w, "session expired", http.StatusUnauthorized)
				return
			}

			ctx := context.WithValue(r.Context(), UserIDKey, userID)
			ctx = context.WithValue(ctx, SessionIDKey, sid)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}
