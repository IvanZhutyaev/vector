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
// в фиксированном окне. При превышении возвращает 429 с Retry-After.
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
	nextCleanup := time.Now().Add(window)

	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			key := rateLimitKey(r)
			now := time.Now()

			mu.Lock()
			if !now.Before(nextCleanup) {
				for k, b := range buckets {
					if now.Sub(b.start) >= window {
						delete(buckets, k)
					}
				}
				nextCleanup = now.Add(window)
			}
			b, ok := buckets[key]
			if !ok && len(buckets) >= 10000 {
				mu.Unlock()
				w.Header().Set("Retry-After", formatSeconds(window.Seconds()))
				http.Error(w, "rate limit capacity", http.StatusTooManyRequests)
				return
			}
			if !ok || now.Sub(b.start) >= window {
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
		if ip := net.ParseIP(strings.TrimSpace(xff)); ip != nil {
			return "ip:" + ip.String()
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
