package telemetry

import (
	"github.com/LeonNonnast/ekd_board/internal/db"
	"github.com/LeonNonnast/ekd_board/internal/httpserver"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"testing/fstest"
)

func TestMetricsRejectsSessionAndMissingToken(t *testing.T) {
	m := New("synthetic-token")
	h := m.MiddlewareRoute(http.NotFoundHandler())
	for _, auth := range []string{"", "Bearer wrong", "Basic synthetic-token"} {
		r := httptest.NewRequest("GET", "/metrics?token=synthetic-token", nil)
		r.Header.Set("Authorization", auth)
		r.Header.Set("Cookie", "__Host-energy_session=synthetic-token")
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if w.Code != 401 || w.Header().Get("Cache-Control") != "no-store" {
			t.Fatal("metrics access", w.Code)
		}
	}
	r := httptest.NewRequest("GET", "/metrics", nil)
	r.Header.Set("Authorization", "Bearer synthetic-token")
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	if w.Code != 200 || !strings.Contains(w.Header().Get("Content-Type"), "version=0.0.4") {
		t.Fatal("exposition", w.Code)
	}
	disabled := httptest.NewRecorder()
	New("").MiddlewareRoute(http.NotFoundHandler()).ServeHTTP(disabled, r)
	if disabled.Code != 401 {
		t.Fatal("missing configuration opened metrics")
	}
}

func TestMetricsContainsNoPrivateLabels(t *testing.T) {
	m := New("synthetic-token")
	m.ObserveEKD("private-account-installation-ip", 429)
	m.ObserveEKD("history", 304)
	h := m.Middleware(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(429) }))
	h.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest("GET", "/v1/installations/private-account/live/events?apiKey=secret", nil))
	got := m.render(gauges{})
	for _, bad := range []string{"private-account", "installation=", "account=", "tenant=", "ip=", "secret", "synthetic-token"} {
		if strings.Contains(got, bad) {
			t.Fatal("private metric", bad)
		}
	}
	for _, line := range strings.Split(got, "\n") {
		if strings.Contains(line, "{") {
			labels := strings.Split(strings.Split(line, "{")[1], "}")[0]
			for _, label := range strings.Split(labels, ",") {
				key := strings.Split(label, "=")[0]
				if key != "endpoint" && key != "status" && key != "le" {
					t.Fatal("unexpected label", key)
				}
			}
		}
	}
	for _, want := range []string{`energy_api_429_total 1`, `energy_api_requests_total{status="4xx"} 1`, `energy_ekd_calls_total{endpoint="history",status="304"} 1`, `energy_sse_connections 0`, `energy_api_duration_seconds_count 1`} {
		if !strings.Contains(got, want) {
			t.Fatal("missing metric", want)
		}
	}
}

func TestMetricsCollectionPostgres(t *testing.T) {
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("requires make postgres-test")
	}
	database, err := db.Open(t.Context(), dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = database.Close() }()
	m := New("synthetic")
	m.Database(database)
	g, err := m.collect(t.Context())
	if err != nil || g.size <= 0 || !g.configured {
		t.Fatal("database collectors", g, err)
	}
}

func TestMetricsSecurityHeaders(t *testing.T) {
	m := New("synthetic-token")
	h := httpserver.New(fstest.MapFS{}, nil, slog.New(slog.NewJSONHandler(io.Discard, nil)), true, m.MiddlewareRoute)
	for _, token := range []string{"", "Bearer synthetic-token"} {
		r := httptest.NewRequest("GET", "/metrics", nil)
		r.Header.Set("Authorization", token)
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		for _, header := range []string{"Content-Security-Policy", "Strict-Transport-Security", "Permissions-Policy", "X-Request-ID"} {
			if w.Header().Get(header) == "" {
				t.Fatal("missing security header", header)
			}
		}
	}
}
