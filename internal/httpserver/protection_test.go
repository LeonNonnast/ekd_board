package httpserver

import (
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/fstest"
)

func TestPanicRecoveryWithRequestID(t *testing.T) {
	h := New(fstest.MapFS{}, nil, slog.New(slog.NewJSONHandler(io.Discard, nil)), true, func(http.Handler) http.Handler {
		return http.HandlerFunc(func(http.ResponseWriter, *http.Request) { panic("private secret") })
	})
	w := httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest("GET", "/v1/me", nil))
	if w.Code != 500 || w.Header().Get("X-Request-ID") == "" || strings.Contains(w.Body.String(), "secret") {
		t.Fatal("unsafe recovery", w)
	}
	assertAPIError(t, w, "internal_error")
}
func TestGlobalAPILimitAndBodyLimit(t *testing.T) {
	h := New(fstest.MapFS{}, nil, slog.New(slog.NewJSONHandler(io.Discard, nil)), true)
	big := httptest.NewRecorder()
	h.ServeHTTP(big, httptest.NewRequest("POST", "/v1/preferences", strings.NewReader(strings.Repeat("x", (1<<20)+1))))
	if big.Code != 413 {
		t.Fatal("body limit", big.Code)
	}
	limited := false
	for range 400 {
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest("GET", "/v1/missing", nil))
		if w.Code == 429 {
			limited = true
			if w.Header().Get("Retry-After") == "" {
				t.Fatal("no retry")
			}
			if !strings.Contains(w.Body.String(), `"code":"api_rate_limited"`) || !strings.Contains(w.Body.String(), `"retryAfterSeconds":1`) {
				t.Fatal("limit contract", w.Body.String())
			}
			break
		}
	}
	if !limited {
		t.Fatal("global limit missing")
	}
	w := httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest("GET", "/healthz", nil))
	if w.Code != 200 {
		t.Fatal("health throttled")
	}
}
