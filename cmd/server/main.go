package main

import (
	"context"
	"encoding/base64"
	"errors"
	"github.com/LeonNonnast/ekd_board/internal/auth"
	"github.com/LeonNonnast/ekd_board/internal/config"
	"github.com/LeonNonnast/ekd_board/internal/credentials/stored"
	"github.com/LeonNonnast/ekd_board/internal/db"
	"github.com/LeonNonnast/ekd_board/internal/httpserver"
	"github.com/LeonNonnast/ekd_board/internal/live"
	"github.com/LeonNonnast/ekd_board/internal/migrations"
	"github.com/LeonNonnast/ekd_board/internal/provider"
	"github.com/LeonNonnast/ekd_board/internal/provider/ekd"
	"github.com/LeonNonnast/ekd_board/internal/provider/sim"
	"github.com/LeonNonnast/ekd_board/internal/syncconsent"
	"github.com/LeonNonnast/ekd_board/internal/syncer"
	"github.com/LeonNonnast/ekd_board/internal/telemetry"
	"github.com/LeonNonnast/ekd_board/internal/webembed"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
)

func run(logger *slog.Logger) error {
	migrateOnly := len(os.Args) == 2 && os.Args[1] == "--migrate-only"
	workerOnly := len(os.Args) == 2 && os.Args[1] == "--worker-only"
	if len(os.Args) > 1 && !workerOnly && !migrateOnly {
		if os.Args[1] == "credentials" {
			return runCredentials(os.Args[2:])
		}
		if os.Args[1] == "kpi" {
			return runKPI(os.Args[2:], os.Stdout)
		}
		return errors.New("unknown server command")
	}
	c, err := config.Load(os.Getenv)
	if err != nil {
		return err
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	metrics := telemetry.New(c.MetricsToken)
	factory := func(key string) provider.Provider { return ekd.New(key).Observe(metrics.ObserveEKD) }
	if c.Provider == "sim" {
		simulator, e := sim.New(sim.Config{Profile: sim.AllDevices, Seed: 1, Now: time.Now().UTC()})
		if e != nil {
			return errors.New("simulator configuration failed")
		}
		factory = func(string) provider.Provider { return simulator }
	}
	var ready httpserver.Ready
	var serverWorker *syncer.Service
	guards := []func(http.Handler) http.Handler{metrics.MiddlewareRoute}
	streams := live.New()
	defer streams.Close()
	if c.DatabaseURL != "" {
		startup, cancel := context.WithTimeout(ctx, 60*time.Second)
		database, e := db.Open(startup, c.DatabaseURL)
		cancel()
		if e != nil {
			return errors.New("database startup failed; check connectivity and migration permissions")
		}
		defer func() { _ = database.Close() }()
		metrics.Database(database)
		if migrateOnly {
			return nil
		}
		purgeCtx, purgeCancel := context.WithCancel(ctx)
		purgeDone := make(chan struct{})
		go func() {
			defer close(purgeDone)
			ticker := time.NewTicker(time.Hour)
			defer ticker.Stop()
			for {
				attempt, finish := context.WithTimeout(purgeCtx, 30*time.Second)
				if err := syncconsent.PurgeDue(attempt, database); err != nil && purgeCtx.Err() == nil {
					logger.Error("sync retention cleanup failed")
				}
				finish()
				select {
				case <-purgeCtx.Done():
					return
				case <-ticker.C:
				}
			}
		}()
		defer func() { purgeCancel(); <-purgeDone }()
		ready = func(ctx context.Context) error { return migrations.Current(ctx, database) }
		if c.SessionSecret != "" {
			secret, e := base64.StdEncoding.DecodeString(c.SessionSecret)
			if e != nil {
				return errors.New("invalid auth secret")
			}
			sessions, e := auth.New(database, c.PublicBaseURL, secret, factory, c.TrustedProxyCIDRs...)
			clear(secret)
			if e != nil {
				return e
			}
			defer sessions.Close()
			if c.CredentialMasterKey != "" {
				master, e := base64.StdEncoding.DecodeString(c.CredentialMasterKey)
				if e != nil {
					return errors.New("invalid credential master key")
				}
				cipher, e := stored.New(master, c.CredentialMasterKeyVersion)
				clear(master)
				if e != nil {
					return e
				}
				sessions.ConfigureStoredCredentials(cipher)
				worker, e := syncer.New(database, cipher, factory)
				if e != nil {
					return e
				}
				if e = worker.Start(ctx); e != nil {
					return errors.New("sync worker startup failed")
				}
				serverWorker = worker
				defer func() {
					if serverWorker == nil {
						return
					}
					shutdown, cancel := context.WithTimeout(context.Background(), 5*time.Second)
					defer cancel()
					if e := serverWorker.Stop(shutdown); e != nil {
						logger.Error("sync worker shutdown failed")
					}
				}()
			}
			sessions.OnRevoke(streams.Revoke)
			guards = append(guards, sessions.Middleware, streams.Middleware(sessions.LiveGrant))
		}
	}
	if migrateOnly {
		return errors.New("migration requires database configuration")
	}
	if workerOnly {
		if c.DatabaseURL == "" || c.SessionSecret == "" || c.CredentialMasterKey == "" {
			return errors.New("worker requires database and credential configuration")
		}
		<-ctx.Done()
		return nil
	}
	server := newHTTPServer(":"+c.Port, metrics.Middleware(httpserver.New(webembed.Files(), ready, logger, (c.Environment == "production" || c.Environment == "staging"), guards...)))

	result := make(chan error, 1)
	go func() { result <- server.ListenAndServe() }()
	logger.Info("server started", "port", c.Port, "environment", c.Environment)
	select {
	case err = <-result:
		if !errors.Is(err, http.ErrServerClosed) {
			return err
		}
		return nil
	case <-ctx.Done():
		streams.Stop()
		shutdown, cancel := context.WithTimeout(context.Background(), 8*time.Second)
		defer cancel()
		workerDone := make(chan error, 1)
		go func() {
			if serverWorker != nil {
				workerDone <- serverWorker.Stop(shutdown)
			} else {
				workerDone <- nil
			}
		}()
		err = server.Shutdown(shutdown)
		workerErr := <-workerDone
		serverWorker = nil
		if workerErr != nil {
			logger.Error("sync worker shutdown failed")
		}
		if err != nil {
			_ = server.Close()
			return err
		}
		return nil
	}
}
func newHTTPServer(addr string, handler http.Handler) *http.Server {
	return &http.Server{Addr: addr, Handler: handler, ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 15 * time.Second, WriteTimeout: 30 * time.Second, IdleTimeout: 60 * time.Second, MaxHeaderBytes: 1 << 20}
}

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	if err := run(logger); err != nil {
		logger.Error("server stopped", "error", err.Error())
		os.Exit(1)
	}
}
