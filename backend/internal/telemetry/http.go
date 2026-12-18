package telemetry

import (
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/IvanZhutyaev/vector/backend/internal/requestid"
	"github.com/IvanZhutyaev/vector/backend/internal/response"
)

func Logger(out io.Writer) *slog.Logger {
	return slog.New(slog.NewJSONHandler(out, &slog.HandlerOptions{
		ReplaceAttr: func(_ []string, a slog.Attr) slog.Attr {
			// Driver and network errors can contain credentials and SQL parameters.
			if err, ok := a.Value.Any().(error); ok {
				return slog.String("error_type", fmt.Sprintf("%T", err))
			}
			return a
		},
	}))
}

type writer struct {
	http.ResponseWriter
	status int
}

func (w *writer) Unwrap() http.ResponseWriter { return w.ResponseWriter }
func (w *writer) WriteHeader(code int) {
	if w.status != 0 {
		return
	}
	w.ResponseWriter.WriteHeader(code)
	if code >= 200 {
		w.status = code
	}
}
func (w *writer) Write(b []byte) (int, error) {
	if w.status == 0 {
		w.status = http.StatusOK
	}
	return w.ResponseWriter.Write(b)
}
func (w *writer) FlushError() error {
	if w.status == 0 {
		w.WriteHeader(http.StatusOK)
	}
	return http.NewResponseController(w.ResponseWriter).Flush()
}

func (w *writer) Flush() { _ = w.FlushError() }

func (o *Observer) Wrap(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		r = r.WithContext(requestid.New(r.Context()))
		id := requestid.From(r.Context())
		w.Header().Set(requestid.Header, id)
		out := &writer{ResponseWriter: w}
		o.active.Inc()
		defer o.active.Dec()
		defer func() {
			failure := recover()
			abort := failure == http.ErrAbortHandler
			if failure != nil && !abort {
				o.panics.Inc()
				if out.status == 0 {
					w.Header().Del("Content-Length")
					response.Error(out, 500, "INTERNAL_ERROR", "Внутренняя ошибка сервера", nil)
				} else {
					// Never append an error envelope to a partially sent NDJSON stream.
					abort = true
				}
			}
			status := out.status
			if status == 0 {
				status = http.StatusOK
			}
			if abort && out.status == 0 {
				status = 499
			}
			// ServeMux redirects may set Pattern to a client-derived path. Only
			// registered patterns in this API contain a method followed by " /".
			route := r.Pattern
			if !strings.Contains(route, " /") || strings.HasPrefix(route, "/") {
				route = "unmatched"
			}
			elapsed := time.Since(start)
			o.requests.WithLabelValues(route, strconv.Itoa(status)).Inc()
			o.latency.WithLabelValues(route).Observe(elapsed.Seconds())
			level := slog.LevelInfo
			switch {
			case status >= 500 || failure != nil:
				level = slog.LevelError
			case status >= 400:
				level = slog.LevelWarn
			}
			if level != slog.LevelInfo || (route != "GET /health" && route != "GET /readyz") {
				o.logger.Log(r.Context(), level, "http_request", "request_id", id, "route", route, "status", status, "duration_ms", elapsed.Milliseconds(), "aborted", abort)
			}
			if abort {
				panic(http.ErrAbortHandler)
			}
		}()
		next.ServeHTTP(out, r)
	})
}
