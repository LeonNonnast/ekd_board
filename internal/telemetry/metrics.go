// Package telemetry exposes a fixed, bounded Prometheus text schema. No caller
// can supply a label value; request paths, identities and credentials stay out.
package telemetry

import (
	"context"
	"crypto/sha256"
	"crypto/subtle"
	"database/sql"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/go-chi/chi/v5/middleware"
)

type Metrics struct {
	mu       sync.Mutex
	calls    [5][14]uint64
	requests [6]uint64
	seconds  float64
	buckets  [8]uint64
	api429   atomic.Uint64
	streams  atomic.Int64
	db       *sql.DB
	token    [32]byte
	enabled  bool
}

func New(token string) *Metrics {
	return &Metrics{token: sha256.Sum256([]byte("Bearer " + token)), enabled: token != ""}
}
func (m *Metrics) Database(db *sql.DB) { m.db = db }

// ObserveEKD accepts adapter-controlled classes only; unknown inputs collapse.
func (m *Metrics) ObserveEKD(endpoint string, status int) {
	i := 4
	switch endpoint {
	case "installations":
		i = 0
	case "key":
		i = 1
	case "now":
		i = 2
	case "history":
		i = 3
	}
	j := statusIndex(status)
	m.mu.Lock()
	m.calls[i][j]++
	m.mu.Unlock()
}
func statusIndex(status int) int {
	switch status {
	case 0:
		return 0
	case 200:
		return 1
	case 304:
		return 2
	case 400:
		return 3
	case 401:
		return 4
	case 403:
		return 5
	case 404:
		return 6
	case 429:
		return 7
	case 500:
		return 8
	case 501:
		return 9
	case 502:
		return 10
	case 503:
		return 11
	case 504:
		return 12
	default:
		return 13
	}
}

func (m *Metrics) Middleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/v1" && !strings.HasPrefix(r.URL.Path, "/v1/") {
			next.ServeHTTP(w, r)
			return
		}
		rw := middleware.NewWrapResponseWriter(w, r.ProtoMajor)
		start := time.Now()
		stream := r.Method == "GET" && strings.HasSuffix(r.URL.Path, "/live/events")
		if stream {
			m.streams.Add(1)
			defer m.streams.Add(-1)
		}
		defer func() {
			elapsed := time.Since(start).Seconds()
			status := rw.Status()
			if status == 0 {
				status = 200
			}
			m.mu.Lock()
			defer m.mu.Unlock()
			if status == 429 {
				m.api429.Add(1)
			}
			index := status / 100
			if index < 1 || index > 5 {
				index = 0
			}
			m.requests[index]++
			m.seconds += elapsed
			for i, b := range [...]float64{.01, .05, .1, .5, 1, 5, 15, 60} {
				if elapsed <= b {
					m.buckets[i]++
				}
			}
		}()
		next.ServeHTTP(rw, r)
	})
}

func (m *Metrics) MiddlewareRoute(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/metrics" {
			next.ServeHTTP(w, r)
			return
		}
		w.Header().Set("Cache-Control", "no-store")
		supplied := sha256.Sum256([]byte(r.Header.Get("Authorization")))
		if !m.enabled || subtle.ConstantTimeCompare(supplied[:], m.token[:]) != 1 {
			w.Header().Set("WWW-Authenticate", `Bearer realm="metrics"`)
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}
		if r.Method != "GET" {
			w.Header().Set("Allow", "GET")
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
		defer cancel()
		gauges, err := m.collect(ctx)
		if err != nil {
			http.Error(w, "metrics unavailable", http.StatusServiceUnavailable)
			return
		}
		w.Header().Set("Content-Type", "text/plain; version=0.0.4; charset=utf-8")
		_, _ = w.Write([]byte(m.render(gauges)))
	})
}

type gauges struct {
	size, used, capacity, lag float64
	configured                bool
}

func (m *Metrics) collect(ctx context.Context) (gauges, error) {
	g := gauges{configured: m.db != nil}
	if m.db == nil {
		return g, nil
	}
	err := m.db.QueryRowContext(ctx, `SELECT pg_database_size(current_database()),
 (SELECT coalesce(sum(used),0) FROM provider_budget WHERE bucket_start >= to_timestamp(floor(extract(epoch FROM now())/900)*900) - interval '45 minutes' AND bucket_start < to_timestamp(floor(extract(epoch FROM now())/900)*900) + interval '15 minutes'),
 (SELECT count(*)*50 FROM provider_budget_state),
 (SELECT coalesce(greatest(extract(epoch FROM now()-min(scheduled_at)),0),0) FROM river_job WHERE state IN ('available','retryable','scheduled') AND scheduled_at <= now())`).Scan(&g.size, &g.used, &g.capacity, &g.lag)
	return g, err
}
func (m *Metrics) render(g gauges) string {
	m.mu.Lock()
	defer m.mu.Unlock()
	var b strings.Builder
	metric := func(name, kind, help string) { fmt.Fprintf(&b, "# HELP %s %s\n# TYPE %s %s\n", name, help, name, kind) }
	metric("energy_api_requests_total", "counter", "Completed API requests by status class.")
	for i := 1; i <= 5; i++ {
		fmt.Fprintf(&b, "energy_api_requests_total{status=\"%dxx\"} %d\n", i, m.requests[i])
	}
	metric("energy_api_429_total", "counter", "API requests rejected with HTTP 429.")
	// Exact 429s are tracked independently of the 4xx class.
	fmt.Fprintf(&b, "energy_api_429_total %d\n", m.api429.Load())
	metric("energy_api_duration_seconds", "histogram", "API duration including stream lifetime.")
	var count uint64
	for _, v := range m.requests {
		count += v
	}
	for i, edge := range [...]float64{.01, .05, .1, .5, 1, 5, 15, 60} {
		fmt.Fprintf(&b, "energy_api_duration_seconds_bucket{le=%q} %d\n", strconv.FormatFloat(edge, 'f', -1, 64), m.buckets[i])
	}
	fmt.Fprintf(&b, "energy_api_duration_seconds_bucket{le=\"+Inf\"} %d\nenergy_api_duration_seconds_sum %g\nenergy_api_duration_seconds_count %d\n", count, m.seconds, count)
	metric("energy_ekd_calls_total", "counter", "Actual EKD transport attempts including 304 and failures.")
	for i, endpoint := range [...]string{"installations", "key", "now", "history", "totals"} {
		for j, status := range [...]string{"transport_error", "200", "304", "400", "401", "403", "404", "429", "500", "501", "502", "503", "504", "other"} {
			fmt.Fprintf(&b, "energy_ekd_calls_total{endpoint=%q,status=%q} %d\n", endpoint, status, m.calls[i][j])
		}
	}
	metric("energy_sse_connections", "gauge", "Active API SSE requests including authorization.")
	fmt.Fprintf(&b, "energy_sse_connections %d\n", m.streams.Load())
	metric("energy_database_configured", "gauge", "Whether database collectors are configured.")
	configured := 0
	if g.configured {
		configured = 1
	}
	fmt.Fprintf(&b, "energy_database_configured %d\n", configured)
	for _, v := range []struct {
		name, help string
		value      float64
	}{
		{"energy_database_bytes", "Current database size in bytes.", g.size},
		{"energy_budget_used", "Aggregated attempts in the current four quarter-hour buckets.", g.used},
		{"energy_budget_capacity", "Aggregated hourly capacity of tracked accounts.", g.capacity},
		{"energy_job_lag_seconds", "Age of oldest due queued River job.", g.lag},
	} {
		metric(v.name, "gauge", v.help)
		fmt.Fprintf(&b, "%s %g\n", v.name, v.value)
	}
	return b.String()
}
