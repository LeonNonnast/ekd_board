package httpserver

import (
	"encoding/json"
	"log/slog"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/go-chi/chi/v5/middleware"
)

func transportError(w http.ResponseWriter, status int, code string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	body := struct {
		Code              string `json:"code"`
		RequestID         string `json:"requestId"`
		RetryAfterSeconds int    `json:"retryAfterSeconds,omitempty"`
	}{Code: code, RequestID: w.Header().Get("X-Request-ID")}
	if status == http.StatusTooManyRequests {
		body.RetryAfterSeconds = 1
	}
	_ = json.NewEncoder(w).Encode(body)
}

// One process-wide bucket for all /v1 traffic, ahead of authentication and DB
// access. The production topology is one replica (ADR-007).
func protection(logger *slog.Logger) func(http.Handler) http.Handler {
	var mu sync.Mutex
	tokens := 300.0
	last := time.Now()
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			rw := middleware.NewWrapResponseWriter(w, r.ProtoMajor)
			defer func() {
				if recover() != nil {
					logger.Error("request panic", "request_id", w.Header().Get("X-Request-ID"))
					if rw.Status() != 0 {
						panic(http.ErrAbortHandler)
					}
					transportError(rw, 500, "internal_error")
				}
			}()
			if r.URL.Path == "/v1" || strings.HasPrefix(r.URL.Path, "/v1/") {
				mu.Lock()
				now := time.Now()
				tokens = min(300, tokens+now.Sub(last).Seconds()*100)
				last = now
				allowed := tokens >= 1
				if allowed {
					tokens--
				}
				mu.Unlock()
				if !allowed {
					rw.Header().Set("Retry-After", "1")
					transportError(rw, 429, "api_rate_limited")
					return
				}
				// Login and individual JSON handlers additionally enforce smaller limits.
				if r.ContentLength > 1<<20 {
					transportError(rw, 413, "invalid_request")
					return
				}
				r.Body = http.MaxBytesReader(rw, r.Body, 1<<20)
			}
			next.ServeHTTP(rw, r)
		})
	}
}
