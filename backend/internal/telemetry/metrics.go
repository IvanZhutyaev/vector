package telemetry

import (
	"context"
	"log/slog"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/collectors"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

type Observer struct {
	logger   *slog.Logger
	registry *prometheus.Registry
	requests *prometheus.CounterVec
	latency  *prometheus.HistogramVec
	active   prometheus.Gauge
	panics   prometheus.Counter
}

func New(logger *slog.Logger) *Observer {
	o := &Observer{
		logger:   logger,
		registry: prometheus.NewRegistry(),
		requests: prometheus.NewCounterVec(prometheus.CounterOpts{Name: "vector_http_requests_total", Help: "API responses by registered pattern and HTTP status."}, []string{"route", "status"}),
		latency:  prometheus.NewHistogramVec(prometheus.HistogramOpts{Name: "vector_http_request_duration_seconds", Help: "Request duration including streamed responses.", Buckets: []float64{.01, .05, .1, .25, .5, 1, 2.5, 5, 10, 30, 60, 90, 180, 240}}, []string{"route"}),
		active:   prometheus.NewGauge(prometheus.GaugeOpts{Name: "vector_http_in_flight", Help: "Requests currently executing."}),
		panics:   prometheus.NewCounter(prometheus.CounterOpts{Name: "vector_http_panics_total", Help: "Recovered handler panics, including interrupted streams."}),
	}
	o.registry.MustRegister(o.active, o.panics, o.requests, o.latency, collectors.NewGoCollector(), collectors.NewProcessCollector(collectors.ProcessCollectorOpts{}))
	return o
}

// Scrapes run both probes concurrently via the registry, with independent
// deadlines. A failed dependency must not suppress the other metrics.
func (o *Observer) Probe(name string, check func(context.Context) bool) {
	o.registry.MustRegister(prometheus.NewGaugeFunc(prometheus.GaugeOpts{
		Name: "vector_dependency_up", Help: "Whether the dependency passed its health check.", ConstLabels: prometheus.Labels{"dependency": name},
	}, func() float64 {
		ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		defer cancel()
		if check(ctx) {
			return 1
		}
		return 0
	}))
}

func (o *Observer) Pool(pool *pgxpool.Pool) {
	o.registry.MustRegister(
		prometheus.NewGaugeFunc(prometheus.GaugeOpts{Name: "vector_db_connections_in_use", Help: "Checked out PostgreSQL connections."}, func() float64 { return float64(pool.Stat().AcquiredConns()) }),
		prometheus.NewGaugeFunc(prometheus.GaugeOpts{Name: "vector_db_connections_max", Help: "PostgreSQL connection pool limit."}, func() float64 { return float64(pool.Stat().MaxConns()) }),
	)
}

func (o *Observer) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.Handle("GET /metrics", promhttp.HandlerFor(o.registry, promhttp.HandlerOpts{MaxRequestsInFlight: 2, Timeout: 5 * time.Second}))
	return mux
}
