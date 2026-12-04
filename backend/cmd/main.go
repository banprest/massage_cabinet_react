package main

import (
	"context"
	"log"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"time"

	"github.com/banprest/massage_cabinet_react/backend/internal/config"
	"github.com/banprest/massage_cabinet_react/backend/internal/httpapi"
	"github.com/jackc/pgx/v5/pgxpool"
)

func main() {
	var handler slog.Handler
	cfg, err := config.Load()
	if err != nil {
		log.Fatal(err)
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
		log.Fatal(err)
	}
	err = pool.Ping(ctx)
	cancel()
	if err != nil {
		pool.Close()
		log.Fatal(err)
	}
	defer pool.Close()

	mux := httpapi.NewRouter()
	server := &http.Server{
		Addr:              addr,
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
	}
	logger.Info("starting HTTP server", "addr", addr, "env", cfg.AppEnv)
	signalCtx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	serverErr := make(chan error, 1)
	go func() {
		serverErr <- server.ListenAndServe()
	}()
	select {
	case err := <-serverErr:
		logger.Error("HTTP server stopped", "error", err)
	case <-signalCtx.Done():
		logger.Info("shutdown requested")

		shutdownCtx, cancelShutdown := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancelShutdown()

		if err := server.Shutdown(shutdownCtx); err != nil {
			logger.Error("HTTP shutdown failed", "error", err)
		}
	}
}
