package middleware

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strconv"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

func TestSessionAccess(t *testing.T) {
	const user = "10000000-0000-4000-8000-000000000001"
	const session = "20000000-0000-4000-8000-000000000002"
	key := []byte("only for test tokens")
	expires := time.Now().Add(time.Hour).Unix()
	signed := func(method jwt.SigningMethod, subject, sid string, exp int64, issued ...int64) string {
		claims := jwt.MapClaims{"sub": subject, "sid": sid}
		if len(issued) > 0 {
			claims["iat"] = issued[0]
		}
		if exp != 0 {
			claims["exp"] = exp
		}
		token, err := jwt.NewWithClaims(method, claims).SignedString(key)
		if err != nil {
			t.Fatal(err)
		}
		return "Bearer " + token
	}
	valid := signed(jwt.SigningMethodHS256, user, session, expires)
	cases := []struct {
		name, header   string
		lookup, active bool
		err            error
		want           int
	}{
		{"missing", "", false, false, nil, 401},
		{"wrong scheme", "Basic example", false, false, nil, 401},
		{"duplicate", valid, false, false, nil, 401},
		{"future", signed(jwt.SigningMethodHS256, user, session, expires, expires), false, false, nil, 401},
		{"expired", signed(jwt.SigningMethodHS256, user, session, 1), false, false, nil, 401},
		{"no expiry", signed(jwt.SigningMethodHS256, user, session, 0), false, false, nil, 401},
		{"wrong algorithm", signed(jwt.SigningMethodHS384, user, session, expires), false, false, nil, 401},
		{"invalid session id", signed(jwt.SigningMethodHS256, user, "", expires), false, false, nil, 401},
		{"invalid user id", signed(jwt.SigningMethodHS256, "bad", session, expires), false, false, nil, 401},
		{"revoked", valid, true, false, nil, 401},
		{"unavailable", valid, true, false, errors.New("offline"), 503},
		{"active", valid, true, true, nil, 204},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			checked, served := false, false
			auth := Auth(key, func(ctx context.Context, sid, uid string) (bool, error) {
				if _, ok := ctx.Deadline(); !ok {
					t.Error("unbounded session lookup")
				}
				checked = true
				if sid != session || uid != user {
					t.Error("wrong session binding")
				}
				return tc.active, tc.err
			})
			next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				served = true
				if r.Context().Value(UserIDKey) != user || r.Context().Value(SessionIDKey) != session {
					t.Error("wrong identity in context")
				}
				w.WriteHeader(204)
			})
			req := httptest.NewRequest("GET", "/api/v1/auth/me", nil)
			req.Header.Set("Authorization", tc.header)
			if tc.name == "duplicate" {
				req.Header.Add("Authorization", valid)
			}
			w := httptest.NewRecorder()
			auth(next).ServeHTTP(w, req)
			if w.Code != tc.want || checked != tc.lookup || served != (tc.want == 204) {
				t.Fatalf("status=%d lookup=%t served=%t", w.Code, checked, served)
			}
		})
	}
}

func TestRateLimitSeparatesAccountsAndGuests(t *testing.T) {
	handler := NewProxy("").RateLimit(1, time.Minute)(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(204) }))
	for _, tc := range []struct {
		user, ip string
		want     int
	}{
		{"alice", "192.0.2.1", 204}, {"bob", "192.0.2.1", 204}, {"alice", "192.0.2.2", 429},
		{"", "192.0.2.1", 204}, {"", "192.0.2.2", 204}, {"", "192.0.2.1", 429},
	} {
		req := httptest.NewRequest("GET", "/", nil)
		req.RemoteAddr = tc.ip + ":8080"
		if tc.user != "" {
			req = req.WithContext(context.WithValue(req.Context(), UserIDKey, tc.user))
		}
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, req)
		if w.Code != tc.want {
			t.Fatalf("%+v got %d", tc, w.Code)
		}
		if tc.want == 429 {
			seconds, err := strconv.Atoi(w.Header().Get("Retry-After"))
			if err != nil || seconds < 1 {
				t.Error("missing retry interval")
			}
		}
	}
}

func TestValidateUUIDParams(t *testing.T) {
	mux := http.NewServeMux()
	mux.Handle("GET /tasks/{id}/matches/{matchId}", ValidateUUIDParams(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(204) })))
	const id = "00000000-0000-4000-8000-000000000001"
	for path, want := range map[string]int{id + "/matches/" + id: 204, "bad/matches/" + id: 400, id + "/matches/bad": 400} {
		w := httptest.NewRecorder()
		mux.ServeHTTP(w, httptest.NewRequest("GET", "/tasks/"+path, nil))
		if w.Code != want {
			t.Errorf("%s got %d", path, w.Code)
		}
	}
}

func TestForwardedClient(t *testing.T) {
	const peer = "192.0.2.1"
	p := NewProxy(peer)
	for _, tc := range []struct {
		proxy   *Proxy
		headers []string
		want    string
	}{
		{NewProxy(""), []string{"192.0.2.2"}, peer},
		{NewProxy("192.0.2.3"), []string{"192.0.2.2"}, peer},
		{p, []string{"192.0.2.2"}, "192.0.2.2"},
		{p, []string{"192.0.2.2, 192.0.2.3"}, peer},
		{p, []string{"192.0.2.2", "192.0.2.3"}, peer},
		{p, []string{"fe80::1%lo"}, peer},
		{p, []string{"::ffff:192.0.2.2"}, "192.0.2.2"},
	} {
		r := httptest.NewRequest("GET", "/", nil)
		r.RemoteAddr = peer + ":3333"
		for _, ip := range tc.headers {
			r.Header.Add("X-Forwarded-For", ip)
		}
		if got := tc.proxy.rateLimitKey(r); got != "ip:"+tc.want {
			t.Errorf("%v: %s", tc.headers, got)
		}
	}
}
