//go:build e2e

// Test-only HTTPS server. Uses the real auth/database/HTTP layers and the provider
// simulator. No production configuration flag can select this executable.
package main

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"io"
	"log"
	"log/slog"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"os/signal"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/LeonNonnast/ekd_board/internal/auth"
	"github.com/LeonNonnast/ekd_board/internal/db"
	"github.com/LeonNonnast/ekd_board/internal/httpserver"
	"github.com/LeonNonnast/ekd_board/internal/provider"
	"github.com/LeonNonnast/ekd_board/internal/provider/sim"
	"github.com/LeonNonnast/ekd_board/internal/webembed"
	"github.com/google/uuid"
)

type simulated struct {
	provider.Provider
	key string
}

func (s simulated) ListInstallations(ctx context.Context, c provider.Conditional) (provider.Installations, error) {
	result, err := s.Provider.ListInstallations(ctx, c)
	if strings.Contains(s.key, "empty") {
		result.Items = nil
	}
	for i := range result.Items {
		result.Items[i].ID = uuid.NewSHA1(uuid.NameSpaceOID, []byte(s.key+result.Items[i].ID)).String()
	}
	return result, err
}
func factory(key string) provider.Provider {
	c := sim.Config{Profile: sim.PVBattery, Now: time.Date(2026, 11, 30, 12, 0, 0, 0, time.UTC)}
	switch {
	case strings.Contains(key, "multiple"):
		c.Profile = sim.Multiple
	case strings.Contains(key, "invalid"):
		c.Failure = provider.KeyInvalid
	case strings.Contains(key, "forbidden"):
		c.Failure = provider.Forbidden
	case strings.Contains(key, "rate"):
		c.Failure = provider.RateLimited
	case strings.Contains(key, "unavailable"):
		c.Failure = provider.Unavailable
	case strings.Contains(key, "slow"):
		c.Delay = 20 * time.Second
	}
	p, err := sim.New(c)
	if err != nil {
		panic(err)
	}
	return simulated{Provider: p, key: key}
}
func run() error {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	database, err := db.Open(ctx, os.Getenv("TEST_DATABASE_URL"))
	if err != nil {
		return err
	}
	defer func() { _ = database.Close() }()
	// Disposable DB has no possible previous provider traffic to recover.
	if _, err = database.ExecContext(ctx, "UPDATE provider_budget_guard SET recovery_until = '1970-01-01'"); err != nil {
		return err
	}
	var mu sync.Mutex
	sessions := map[string]*auth.Service{}
	defer func() {
		for _, s := range sessions {
			s.Close()
		}
	}()
	guard := func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if !strings.HasPrefix(r.URL.Path, "/v1/") {
				next.ServeHTTP(w, r)
				return
			}
			id := r.Header.Get("X-E2E-Context")
			// Hash even synthetic test IDs. Context isolation preserves real login limits.
			h := sha256.Sum256([]byte(id))
			id = hex.EncodeToString(h[:])
			mu.Lock()
			s := sessions[id]
			if s == nil {
				key := make([]byte, 32)
				if _, e := rand.Read(key); e != nil {
					mu.Unlock()
					http.Error(w, "entropy", 500)
					return
				}
				var e error
				s, e = auth.New(database, "https://127.0.0.1:18443", key, factory)
				clear(key)
				if e != nil {
					mu.Unlock()
					http.Error(w, "setup", 500)
					return
				}
				sessions[id] = s
			}
			mu.Unlock()
			s.Middleware(next).ServeHTTP(w, r)
		})
	}
	handler := httpserver.New(webembed.Files(), database.PingContext, slog.New(slog.NewTextHandler(io.Discard, nil)), false, guard)
	server := httptest.NewUnstartedServer(handler)
	_ = server.Listener.Close()
	server.Listener, err = net.Listen("tcp", "127.0.0.1:18443")
	if err != nil {
		return err
	}
	server.Config.ReadHeaderTimeout = 5 * time.Second
	server.Config.WriteTimeout = 30 * time.Second
	server.StartTLS()
	defer server.Close()
	<-ctx.Done()
	return nil
}
func main() {
	if err := run(); err != nil {
		log.Fatal("test server failed")
	}
}
