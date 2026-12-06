package main

import (
	"context"
	"encoding/json"
	"github.com/ryuzaki644/kyn/internal/config"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
)

func healthz(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
}

func versionHandler(version string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]string{"version": version})
	}
}

// newLogger: readable text logs on your machine, JSON logs everywhere else.
// Both handler types satisfy the slog.Handler interface, so either fits in `handler`.
func newLogger(env string) *slog.Logger {
	var handler slog.Handler
	if env == "dev" {
		handler = slog.NewTextHandler(os.Stdout, nil)
	} else {
		handler = slog.NewJSONHandler(os.Stdout, nil)
	}
	return slog.New(handler)
}
func main() {
	cfg, err := config.Load()
	if err != nil {
		slog.Error("invalid config", "error", err)
		os.Exit(1)
	}

	slog.SetDefault(newLogger(cfg.Env))

	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", healthz)
	mux.HandleFunc("GET /version", versionHandler(cfg.Version))

	// An explicit server with timeouts (http.ListenAndServe has none).
	srv := &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,  // Slowloris protection
		ReadTimeout:       10 * time.Second, // max time to read the full request
		WriteTimeout:      10 * time.Second, // max time to write the response
		IdleTimeout:       60 * time.Second, // keep-alive connections
	}

	// ctx gets cancelled when Ctrl+C (SIGINT) or SIGTERM (Kubernetes) arrives.
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	// Start the server in a goroutine, because ListenAndServe blocks forever.
	// If it fails (e.g. port in use), the error comes back through errCh.
	errCh := make(chan error, 1)
	go func() {
		slog.Info("server starting", "addr", srv.Addr, "env", cfg.Env, "version", cfg.Version)
		errCh <- srv.ListenAndServe()
	}()

	// Wait for whichever happens first: the server crashing, or a shutdown signal.
	select {
	case err := <-errCh:
		slog.Error("server failed", "error", err)
		os.Exit(1)
	case <-ctx.Done():
		slog.Info("shutdown signal received")
	}

	// Graceful shutdown: stop accepting new requests and give in-flight ones up to 10s to finish.
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := srv.Shutdown(shutdownCtx); err != nil {
		slog.Error("graceful shutdown failed", "error", err)
		os.Exit(1)
	}
	slog.Info("server stopped cleanly")
}
