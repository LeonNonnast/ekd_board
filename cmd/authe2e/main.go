//go:build e2e

// Test-only HTTPS server. Uses the real auth/database/HTTP layers and the provider
// simulator. No production configuration flag can select this executable.
package main

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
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
	"sync/atomic"
	"syscall"
	"time"

	"github.com/LeonNonnast/ekd_board/internal/auth"
	"github.com/LeonNonnast/ekd_board/internal/credentials/stored"
	"github.com/LeonNonnast/ekd_board/internal/db"
	"github.com/LeonNonnast/ekd_board/internal/httpserver"
	"github.com/LeonNonnast/ekd_board/internal/live"
	"github.com/LeonNonnast/ekd_board/internal/provider"
	"github.com/LeonNonnast/ekd_board/internal/provider/sim"
	"github.com/LeonNonnast/ekd_board/internal/syncer"
	"github.com/LeonNonnast/ekd_board/internal/webembed"
	"github.com/google/uuid"
)

type metrics struct {
	Calls  atomic.Int64
	Active atomic.Int64
}

type simulated struct {
	stats *metrics
	provider.Provider
	key string
}

func (s simulated) ListInstallations(ctx context.Context, c provider.Conditional) (provider.Installations, error) {
	result, err := s.Provider.ListInstallations(ctx, c)
	if strings.Contains(s.key, "empty") {
		result.Items = nil
	}
	for i := range result.Items {
		result.Items[i].ID = uuid.NewSHA1(uuid.NameSpaceOID, []byte(strings.TrimSuffix(s.key, "_rotated")+result.Items[i].ID)).String()
	}
	return result, err
}
func (s simulated) original(id string) string {
	for _, candidate := range []string{"00000000-0000-4000-8000-000000000001", "00000000-0000-4000-8000-000000000002"} {
		if uuid.NewSHA1(uuid.NameSpaceOID, []byte(strings.TrimSuffix(s.key, "_rotated")+candidate)).String() == id {
			return candidate
		}
	}
	return id
}
func (s simulated) Now(ctx context.Context, id string, c provider.Conditional) (provider.Data, error) {
	if s.stats != nil {
		s.stats.Calls.Add(1)
	}
	if strings.Contains(s.key, "livepause") {
		return provider.Data{}, &provider.Error{Class: provider.RateLimited, RetryAt: time.Now().Add(4 * time.Minute)}
	}
	data, err := s.Provider.Now(ctx, s.original(id), c)
	if strings.Contains(s.key, "stale") {
		data.FetchedAt = time.Now().Add(-20 * time.Minute)
	}
	if strings.Contains(s.key, "missing") {
		for i := range data.Series {
			if data.Series[i].Channel == provider.PV {
				data.Series[i].Samples[0].Value = nil
				data.Series[i].Samples[0].Quality = provider.UnavailableQuality
			}
		}
	}
	return data, err
}
func (s simulated) History(ctx context.Context, id string, q provider.Query, c provider.Conditional) (provider.Data, error) {
	data, err := s.Provider.History(ctx, s.original(id), q, c)
	// Synthetic empty history only; inventory and current readings stay usable.
	if strings.Contains(s.key, "historyblank") && q.LocalDate == "2026-01-02" {
		for i := range data.Series {
			data.Series[i].Samples = nil
		}
	}
	return data, err
}
func factory(key string) provider.Provider {
	c := sim.Config{Profile: sim.PVBattery, Now: time.Now().UTC()}
	switch {
	case strings.Contains(key, "luecke"):
		c.Profile = sim.Gap
	case strings.Contains(key, "nur_pv"):
		c.Profile = sim.PVOnly
	case strings.Contains(key, "wallbox"):
		c.Profile = sim.AllDevices
	case strings.Contains(key, "nacht"):
		c.Profile = sim.Night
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
	master := make([]byte, 32)
	if _, err = rand.Read(master); err != nil {
		return err
	}
	cipher, err := stored.New(master, 1)
	clear(master)
	if err != nil {
		return err
	}
	worker, err := syncer.New(database, cipher, factory)
	if err != nil {
		return err
	}
	if err = worker.Start(ctx); err != nil {
		return err
	}
	defer func() {
		stop, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_ = worker.Stop(stop)
	}()
	// Accelerate scheduling only in this test executable; imports and fences are real.
	go func() {
		ticker := time.NewTicker(time.Second)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				_ = worker.Schedule(ctx)
			}
		}
	}()
	var mu sync.Mutex
	sessions := map[string]*auth.Service{}
	counters := map[string]*metrics{}
	streams := live.New()
	defer streams.Close()
	defer func() {
		for _, s := range sessions {
			s.Close()
		}
	}()
	guard := func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if !strings.HasPrefix(r.URL.Path, "/v1/") && r.URL.Path != "/__e2e/stats" && r.URL.Path != "/v1/__e2e/storage" {
				next.ServeHTTP(w, r)
				return
			}
			id := r.Header.Get("X-E2E-Context")
			// Hash even synthetic test IDs. Context isolation preserves real login limits.
			h := sha256.Sum256([]byte(id))
			id = hex.EncodeToString(h[:])
			mu.Lock()
			stats := counters[id]
			if stats == nil {
				stats = &metrics{}
				counters[id] = stats
			}
			if r.URL.Path == "/__e2e/stats" {
				mu.Unlock()
				w.Header().Set("Content-Type", "application/json")
				_ = json.NewEncoder(w).Encode(map[string]int64{"calls": stats.Calls.Load(), "active": stats.Active.Load()})
				return
			}
			s := sessions[id]
			if s == nil {
				key := make([]byte, 32)
				if _, e := rand.Read(key); e != nil {
					mu.Unlock()
					http.Error(w, "entropy", 500)
					return
				}
				var e error
				s, e = auth.New(database, "https://127.0.0.1:18443", key, func(key string) provider.Provider { p := factory(key).(simulated); p.stats = stats; return p })
				clear(key)
				if e != nil {
					mu.Unlock()
					http.Error(w, "setup", 500)
					return
				}
				s.ConfigureStoredCredentials(cipher)
				s.OnRevoke(streams.Revoke)
				sessions[id] = s
			}
			mu.Unlock()
			if strings.HasSuffix(r.URL.Path, "/live/events") {
				stats.Active.Add(1)
				defer stats.Active.Add(-1)
			}
			if r.URL.Path == "/v1/__e2e/storage" {
				s.Middleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
					access, ok := auth.FromContext(r.Context())
					if !ok || !access.Authorized || !access.AccountID.Valid {
						http.Error(w, "unauthorized", 401)
						return
					}
					var readings, credentials, jobs int
					err := database.QueryRowContext(r.Context(), `SELECT (SELECT count(*) FROM energy_interval WHERE account_id=$1)+(SELECT count(*) FROM measurement WHERE account_id=$1),(SELECT count(*) FROM stored_credential WHERE account_id=$1),(SELECT count(*) FROM sync_state WHERE account_id=$1)`, access.AccountID.UUID).Scan(&readings, &credentials, &jobs)
					if err != nil {
						http.Error(w, "storage", 500)
						return
					}
					w.Header().Set("Cache-Control", "no-store")
					_ = json.NewEncoder(w).Encode(map[string]int{"readings": readings, "credentials": credentials, "jobs": jobs})
				})).ServeHTTP(w, r)
				return
			}
			s.Middleware(streams.Middleware(s.LiveGrant)(next)).ServeHTTP(w, r)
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
