package main

import (
	"context"
	"errors"
	"github.com/LeonNonnast/ekd_board/internal/config"
	"github.com/LeonNonnast/ekd_board/internal/db"
	"github.com/LeonNonnast/ekd_board/internal/httpserver"
	"github.com/LeonNonnast/ekd_board/internal/migrations"
	"github.com/LeonNonnast/ekd_board/internal/webembed"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
)

func run(logger *slog.Logger) error {
	c, err := config.Load(os.Getenv)
	if err != nil {
		return err
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	var ready httpserver.Ready
	if c.DatabaseURL != "" {
		startup, cancel := context.WithTimeout(ctx, 60*time.Second)
		database, e := db.Open(startup, c.DatabaseURL)
		cancel()
		if e != nil {
			return errors.New("database startup failed; check connectivity and migration permissions")
		}
		defer func() { _ = database.Close() }()
		ready = func(ctx context.Context) error { return migrations.Current(ctx, database) }
	}
	server := &http.Server{Addr: ":" + c.Port, Handler: httpserver.New(webembed.Files(), ready, logger, c.Environment == "production"), ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 15 * time.Second, WriteTimeout: 30 * time.Second, IdleTimeout: 60 * time.Second, MaxHeaderBytes: 1 << 20}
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
		shutdown, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if err = server.Shutdown(shutdown); err != nil {
			_ = server.Close()
			return err
		}
		return nil
	}
}
func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	if err := run(logger); err != nil {
		logger.Error("server stopped", "error", err.Error())
		os.Exit(1)
	}
}
