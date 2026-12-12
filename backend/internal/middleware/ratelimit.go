package middleware

import (
	"net"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"
)

// RateLimit ограничивает число запросов на ключ (user_id из JWT или IP)
// в скользящем окне. При превышении возвращает 429 с Retry-After.
func RateLimit(maxRequests int, window time.Duration) func(http.Handler) http.Handler {
	if maxRequests <= 0 {
		maxRequests = 1
	}
	type bucket struct {
		start time.Time
		count int
	}
	var mu sync.Mutex
	buckets := make(map[string]*bucket)

	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			key := rateLimitKey(r)
			now := time.Now()

			mu.Lock()
			b, ok := buckets[key]
			if !ok || now.Sub(b.start) >= window {
				if len(buckets) > 10000 {
					buckets = make(map[string]*bucket)
				}
				b = &bucket{start: now}
				buckets[key] = b
			}
			b.count++
			allowed := b.count <= maxRequests
			retryAfter := time.Until(b.start.Add(window)).Seconds()
			mu.Unlock()

			if !allowed {
				w.Header().Set("Retry-After", formatSeconds(retryAfter))
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(http.StatusTooManyRequests)
				_, _ = w.Write([]byte(`{"success":false,"error":{"code":"RATE_LIMITED","message":"too many requests, try again later"}}`))
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}

func rateLimitKey(r *http.Request) string {
	if userID, ok := r.Context().Value(UserIDKey).(string); ok && userID != "" {
		return "user:" + userID
	}
	// За прокси (vite/nginx) RemoteAddr — адрес прокси, все юзеры попадают
	// в один IP-бакет и делят лимит. Берём реальный IP из X-Forwarded-For.
	if xff := r.Header.Get("X-Forwarded-For"); xff != "" {
		if ip := strings.TrimSpace(strings.Split(xff, ",")[0]); ip != "" {
			return "ip:" + ip
		}
	}
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return "ip:" + r.RemoteAddr
	}
	return "ip:" + host
}

func formatSeconds(seconds float64) string {
	s := int(seconds) + 1
	if s < 1 {
		s = 1
	}
	return strconv.Itoa(s)
}
