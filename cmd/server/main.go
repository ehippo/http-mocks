package main

import (
	"context"
	"flag"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/yourorg/httpmock/internal/handler"
	"github.com/yourorg/httpmock/internal/store"
)

func main() {
	var (
		addr     = flag.String("addr", envOrDefault("ADDR", ":8080"), "listen address")
		dbPath   = flag.String("db", envOrDefault("DB_PATH", "/data/mocks.db"), "SQLite database path")
		logLevel = flag.String("log-level", envOrDefault("LOG_LEVEL", "info"), "log level")
	)
	flag.Parse()

	var level slog.Level
	if err := level.UnmarshalText([]byte(*logLevel)); err != nil {
		level = slog.LevelInfo
	}
	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: level}))
	slog.SetDefault(logger)

	s, err := store.NewSQLiteStore(*dbPath)
	if err != nil {
		logger.Error("failed to open store", "err", err)
		os.Exit(1)
	}
	logger.Info("store opened", "path", *dbPath)

	mh := handler.NewMocksHandler(s)
	ms := handler.NewMockServer(s, logger)

	r := chi.NewRouter()
	r.Use(middleware.RequestID, middleware.RealIP, middleware.Logger, middleware.Recoverer)
	r.Use(middleware.Timeout(30 * time.Second))

	// Management API & UI
	r.Get("/health", handler.HealthHandler)
	r.Get("/ui", handler.UIHandler)
	r.Route("/api", func(r chi.Router) {
		r.Route("/mocks", func(r chi.Router) {
			r.Get("/", mh.List)
			r.Post("/", mh.Create)
			r.Get("/{id}", mh.Get)
			r.Put("/{id}", mh.Update)
			r.Delete("/{id}", mh.Delete)
		})
		r.Route("/hits", func(r chi.Router) {
			r.Get("/", mh.ListHits)
			r.Delete("/", mh.ClearHits)
		})
	})

	// Mock catch-all (everything NOT starting with /api, /ui, /health)
	r.HandleFunc("/*", ms.ServeHTTP)

	srv := &http.Server{Addr: *addr, Handler: r}

	go func() {
		logger.Info("httpmock server listening", "addr", *addr, "ui", "/ui")
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.Error("server error", "err", err)
			os.Exit(1)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	logger.Info("shutting down...")

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	_ = srv.Shutdown(ctx)

	logger.Info("shutdown complete")
}

func envOrDefault(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}
