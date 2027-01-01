package main

import (
	"context"
	"errors"
	"expvar"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"runtime"
	"syscall"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo}))
	addr := getEnv("HTTP_ADDR", ":8080")
	startTime := time.Now()

	r := chi.NewRouter()
	r.Use(middleware.RequestID)
	r.Use(middleware.Recoverer)
	r.Use(middleware.Timeout(15 * time.Second))

	r.Get("/healthz", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok"))
	})

	r.Get("/readyz", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ready"))
	})

	r.Get("/metrics", func(w http.ResponseWriter, _ *http.Request) {
		var mem runtime.MemStats
		runtime.ReadMemStats(&mem)

		w.Header().Set("Content-Type", "text/plain; version=0.0.4; charset=utf-8")
		_, _ = fmt.Fprintf(w, "# HELP gateway_uptime_seconds Seconds since gateway start.\n")
		_, _ = fmt.Fprintf(w, "# TYPE gateway_uptime_seconds gauge\n")
		_, _ = fmt.Fprintf(w, "gateway_uptime_seconds %.2f\n", time.Since(startTime).Seconds())

		_, _ = fmt.Fprintf(w, "# HELP gateway_goroutines Number of active goroutines.\n")
		_, _ = fmt.Fprintf(w, "# TYPE gateway_goroutines gauge\n")
		_, _ = fmt.Fprintf(w, "gateway_goroutines %d\n", runtime.NumGoroutine())

		_, _ = fmt.Fprintf(w, "# HELP gateway_heap_alloc_bytes Current heap allocation in bytes.\n")
		_, _ = fmt.Fprintf(w, "# TYPE gateway_heap_alloc_bytes gauge\n")
		_, _ = fmt.Fprintf(w, "gateway_heap_alloc_bytes %d\n", mem.HeapAlloc)

		if v := expvar.Get("webhooks_received"); v != nil {
			_, _ = fmt.Fprintf(w, "# HELP gateway_webhooks_received_total Total webhooks received.\n")
			_, _ = fmt.Fprintf(w, "# TYPE gateway_webhooks_received_total counter\n")
			_, _ = fmt.Fprintf(w, "gateway_webhooks_received_total %s\n", v.String())
		}
	})

	srv := &http.Server{
		Addr:              addr,
		Handler:           r,
		ReadHeaderTimeout: 5 * time.Second,
	}

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	go func() {
		logger.Info("starting gateway", "addr", addr)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			logger.Error("server failed", "err", err)
			os.Exit(1)
		}
	}()

	<-ctx.Done()
	logger.Info("shutting down gateway")

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := srv.Shutdown(shutdownCtx); err != nil {
		logger.Error("graceful shutdown failed", "err", err)
		os.Exit(1)
	}
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
