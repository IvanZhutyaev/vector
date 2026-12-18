package middleware

import (
	"context"
	"net"
	"net/http"
	"net/netip"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"
)

// A Compose proxy can change addresses after a restart. Only trust the
// configured peer and fall back to the socket address on DNS failure.
type Proxy struct {
	host    string
	mu      sync.Mutex
	expires time.Time
	peers   []netip.Addr
}

func NewProxy(host string) *Proxy { return &Proxy{host: host} }

func (p *Proxy) trusted(ctx context.Context, host string) bool {
	if p == nil || p.host == "" {
		return false
	}
	peer, err := netip.ParseAddr(host)
	if err != nil {
		return false
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	if time.Now().After(p.expires) {
		lookup, cancel := context.WithTimeout(ctx, 500*time.Millisecond)
		defer cancel()
		ips, err := net.DefaultResolver.LookupNetIP(lookup, "ip", p.host)
		p.expires = time.Now().Add(10 * time.Second)
		p.peers = nil
		if err == nil {
			for _, ip := range ips {
				p.peers = append(p.peers, ip.Unmap())
			}
		}
	}
	return slices.Contains(p.peers, peer.Unmap())
}

// RateLimit ограничивает число запросов на ключ (user_id из JWT или IP)
// в фиксированном окне. При превышении возвращает 429 с Retry-After.
func (proxy *Proxy) RateLimit(maxRequests int, window time.Duration) func(http.Handler) http.Handler {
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
			key := proxy.rateLimitKey(r)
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

func (proxy *Proxy) rateLimitKey(r *http.Request) string {
	if userID, ok := r.Context().Value(UserIDKey).(string); ok && userID != "" {
		return "user:" + userID
	}
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return "ip:" + r.RemoteAddr
	}
	if values := r.Header.Values("X-Forwarded-For"); len(values) == 1 && proxy.trusted(r.Context(), host) {
		if ip, err := netip.ParseAddr(strings.TrimSpace(values[0])); err == nil && ip.Zone() == "" {
			return "ip:" + ip.Unmap().String()
		}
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
