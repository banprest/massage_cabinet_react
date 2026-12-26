package main

import (
	"context"
	"log"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"

	"github.com/alexedwards/scs/pgxstore"
	"github.com/alexedwards/scs/v2"
	"github.com/banprest/massage_cabinet_react/backend/internal/auth"
	"github.com/banprest/massage_cabinet_react/backend/internal/config"
	"github.com/banprest/massage_cabinet_react/backend/internal/httpapi"
	"github.com/banprest/massage_cabinet_react/backend/internal/ratelimit"
	"github.com/jackc/pgx/v5/pgxpool"
)

var version = "dev"

func run() error {
	var handler slog.Handler
	cfg, err := config.Load()
	if err != nil {
		return err
	}
	if cfg.AppEnv == "production" {
		handler = slog.NewJSONHandler(os.Stdout, nil)
	} else {
		handler = slog.NewTextHandler(os.Stdout, nil)
	}
	addr := ":" + cfg.Port
	logger := slog.New(handler)

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	pool, err := pgxpool.New(ctx, cfg.DatabaseURL)
	if err != nil {
		cancel()
		return err
	}
	defer pool.Close()
	err = pool.Ping(ctx)
	cancel()
	if err != nil {
		return err
	}

	store := pgxstore.New(pool)
	defer store.StopCleanup()

	sessions := scs.New()
	sessions.Store = store
	sessions.Cookie.Secure = cfg.AppEnv == "production"

	users := auth.NewStore(pool)
	loginLimiter := ratelimit.New(5, time.Minute)
	apiHandler := httpapi.NewHandler(pool, version, users, sessions, loginLimiter)
	server := &http.Server{
		Addr:              addr,
		Handler:           apiHandler,
		ReadHeaderTimeout: 5 * time.Second,
	}
	logger.Info("starting HTTP server", "addr", addr, "env", cfg.AppEnv)
	signalCtx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)

	var workers sync.WaitGroup
	workers.Go(func() {
		loginLimiter.RunCleanup(signalCtx, time.Minute)
	})
	defer func() {
		stop()
		workers.Wait()
	}()

	serverErr := make(chan error, 1)
	go func() {
		serverErr <- server.ListenAndServe()
	}()
	select {
	case err := <-serverErr:
		return err
	case <-signalCtx.Done():
		logger.Info("shutdown requested")

		shutdownCtx, cancelShutdown := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancelShutdown()

		if err := server.Shutdown(shutdownCtx); err != nil {
			return err
		}
	}
	return nil
}

func main() {
	if err := run(); err != nil {
		log.Print(err)
		os.Exit(1)
	}
}
