package httpserver

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"github.com/LeonNonnast/ekd_board/internal/api"
	"github.com/go-chi/chi/v5"
	"io/fs"
	"log/slog"
	"net/http"
	"regexp"
	"strings"
	"time"
)

type Ready func(context.Context) error

func New(files fs.FS, ready Ready, logger *slog.Logger, production bool, guards ...func(http.Handler) http.Handler) http.Handler {
	r := chi.NewRouter()
	hashed := regexp.MustCompile(`-[A-Za-z0-9_-]{8,}\.[a-z0-9]+$`)
	r.Use(func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
			id := make([]byte, 16)
			if _, err := rand.Read(id); err != nil {
				http.Error(w, "unavailable", http.StatusServiceUnavailable)
				return
			}
			requestID := hex.EncodeToString(id)
			w.Header().Set("X-Request-ID", requestID)
			w.Header().Set("Content-Security-Policy", "default-src 'self'; script-src 'self'; style-src 'self' 'unsafe-inline'; img-src 'self' data:; font-src 'self'; connect-src 'self'; object-src 'none'; base-uri 'none'; frame-ancestors 'none'; form-action 'self'")
			w.Header().Set("X-Content-Type-Options", "nosniff")
			w.Header().Set("Referrer-Policy", "no-referrer")
			w.Header().Set("X-Frame-Options", "DENY")
			w.Header().Set("Permissions-Policy", "camera=(), microphone=(), geolocation=()")
			if production {
				w.Header().Set("Strict-Transport-Security", "max-age=31536000")
			}
			w.Header().Set("Cache-Control", "no-store")
			start := time.Now()
			next.ServeHTTP(w, req)
			// Do not log URLs, query strings, IPs, cookies or headers.
			logger.Info("request", "request_id", requestID, "method", req.Method, "duration_ms", time.Since(start).Milliseconds())
		})
	})
	r.Use(protection(logger))
	for _, guard := range guards {
		r.Use(guard)
	}
	jsonResponse := func(w http.ResponseWriter, status int, value string) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		_ = json.NewEncoder(w).Encode(map[string]string{"status": value})
	}
	r.Get("/healthz", func(w http.ResponseWriter, _ *http.Request) { jsonResponse(w, 200, "ok") })
	r.Get("/readyz", func(w http.ResponseWriter, req *http.Request) {
		ctx, cancel := context.WithTimeout(req.Context(), 2*time.Second)
		defer cancel()
		if ready == nil || ready(ctx) != nil {
			jsonResponse(w, 503, "not_ready")
			return
		}
		jsonResponse(w, 200, "ready")
	})
	api.Register(r)
	api404 := api.NotFound
	r.HandleFunc("/v1", api404)
	r.HandleFunc("/v1/*", api404)
	static := http.FileServer(http.FS(files))
	r.Get("/*", func(w http.ResponseWriter, req *http.Request) {
		path := strings.TrimPrefix(req.URL.Path, "/")
		if strings.HasPrefix(path, "assets/") || path == "sw.js" || path == "manifest.webmanifest" {
			if strings.Contains(path, "..") {
				http.NotFound(w, req)
				return
			}
			if _, err := fs.Stat(files, path); err != nil {
				http.NotFound(w, req)
				return
			}
			if hashed.MatchString(path) {
				w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
			} else {
				w.Header().Set("Cache-Control", "no-cache")
			}
			if path == "manifest.webmanifest" {
				w.Header().Set("Content-Type", "application/manifest+json")
			}
			static.ServeHTTP(w, req)
			return
		}
		if path != "" && path != "index.html" && path != "beispiel" && path != "hilfe" && path != "impressum" && path != "datenschutz" && path != "app" && !strings.HasPrefix(path, "app/") {
			http.NotFound(w, req)
			return
		}
		b, err := fs.ReadFile(files, "index.html")
		if err != nil {
			http.Error(w, "unavailable", http.StatusServiceUnavailable)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		w.Header().Set("Cache-Control", "no-cache")
		_, _ = w.Write(b)
	})
	return r
}
