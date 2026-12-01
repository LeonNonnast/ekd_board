package httpserver

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/fstest"
)

func TestRoutes(t *testing.T) {
	files := fstest.MapFS{"index.html": {Data: []byte("<html>Energy Dashboard</html>")}, "assets/main-Abcdef12.js": {Data: []byte("export{}")}, "sw.js": {Data: []byte("export{}")}, "manifest.webmanifest": {Data: []byte("{}")}}
	for _, tc := range []struct {
		path           string
		status         int
		cache, content string
	}{
		{"/", 200, "no-cache", "text/html"}, {"/beispiel", 200, "no-cache", "text/html"}, {"/hilfe", 200, "no-cache", "text/html"}, {"/sw.js", 200, "no-cache", "javascript"}, {"/manifest.webmanifest", 200, "no-cache", "application/manifest+json"}, {"/app/login", 200, "no-cache", "text/html"}, {"/app/deep/route", 200, "no-cache", "text/html"}, {"/impressum", 200, "no-cache", "text/html"}, {"/datenschutz", 200, "no-cache", "text/html"}, {"/healthz", 200, "no-store", "application/json"}, {"/readyz", 200, "no-store", "application/json"}, {"/v1/unknown", 404, "no-store", "application/json"}, {"/v1", 404, "no-store", "application/json"}, {"/assets/main-Abcdef12.js", 200, "public, max-age=31536000, immutable", "javascript"}, {"/assets/missing.js", 404, "no-store", "text/plain"}, {"/missing", 404, "no-store", "text/plain"},
	} {
		t.Run(tc.path, func(t *testing.T) {
			h := New(files, func(context.Context) error { return nil }, slog.New(slog.NewJSONHandler(io.Discard, nil)), true)
			w := httptest.NewRecorder()
			h.ServeHTTP(w, httptest.NewRequest("GET", tc.path, nil))
			if w.Code != tc.status {
				t.Fatalf("status %d", w.Code)
			}
			if w.Header().Get("Cache-Control") != tc.cache {
				t.Fatal("cache", w.Header())
			}
			if !strings.Contains(w.Header().Get("Content-Type"), tc.content) {
				t.Fatal("content type", w.Header())
			}
			for _, k := range []string{"X-Request-ID", "Content-Security-Policy", "Strict-Transport-Security", "X-Content-Type-Options", "Referrer-Policy", "Permissions-Policy", "X-Frame-Options"} {
				if w.Header().Get(k) == "" {
					t.Fatal("missing", k)
				}
			}
			csp := w.Header().Get("Content-Security-Policy")
			if !strings.Contains(csp, "script-src 'self';") || !strings.Contains(csp, "frame-ancestors 'none'") {
				t.Fatal("unsafe CSP")
			}
		})
	}
	for _, ready := range []Ready{nil, func(context.Context) error { return errors.New("secret database info") }} {
		h := New(files, ready, slog.New(slog.NewJSONHandler(io.Discard, nil)), false)
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest("GET", "/readyz", nil))
		if w.Code != 503 || strings.Contains(w.Body.String(), "secret") {
			t.Fatal("readiness failure exposed")
		}
	}
}
