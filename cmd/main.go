// Command basic_exporter exposes host system and network metrics for Prometheus.
package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"time"

	"org.donghyuns.com/exporter/basic/internal/config"
	"org.donghyuns.com/exporter/basic/internal/metrics"
)

const shutdownTimeout = 5 * time.Second

func main() {
	if err := run(); err != nil {
		slog.Error("exporter failed", "error", err)
		os.Exit(1)
	}
}

func run() error {
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("load config: %w", err)
	}

	scheduler, err := metrics.NewScheduler(time.Duration(cfg.Interval) * time.Second)
	if err != nil {
		return fmt.Errorf("create metrics scheduler: %w", err)
	}

	srv := newServer(cfg, scheduler.Handler())

	errCh := make(chan error, 1)
	go func() {
		errCh <- srv.ListenAndServe()
	}()

	done := make(chan struct{})
	go func() {
		defer close(done)
		if err := scheduler.Run(ctx); err != nil {
			slog.Error("metrics scheduler stopped", "error", err)
		}
	}()

	slog.Info("exporter listening",
		"url", "http://"+srv.Addr+"/metrics",
		"interval_seconds", cfg.Interval,
	)

	select {
	case err := <-errCh:
		stop()
		<-done
		if errors.Is(err, http.ErrServerClosed) {
			return nil
		}
		return fmt.Errorf("serve metrics: %w", err)
	case <-ctx.Done():
		slog.Info("shutting down")
		shutdownCtx, cancel := context.WithTimeout(context.Background(), shutdownTimeout)
		defer cancel()

		shutdownErr := srv.Shutdown(shutdownCtx)
		serveErr := <-errCh
		<-done
		if shutdownErr != nil {
			return fmt.Errorf("shutdown server: %w", shutdownErr)
		}
		if serveErr != nil && !errors.Is(serveErr, http.ErrServerClosed) {
			return fmt.Errorf("serve metrics: %w", serveErr)
		}
		return nil
	}
}

// newServer builds the HTTP server exposing only /metrics from the supplied
// handler, using the configured host and port.
func newServer(cfg *config.AppConfig, handler http.Handler) *http.Server {
	mux := http.NewServeMux()
	mux.Handle("/metrics", handler)

	return &http.Server{
		Addr:           net.JoinHostPort(cfg.Host, strconv.Itoa(cfg.Port)),
		Handler:        mux,
		WriteTimeout:   30 * time.Second,
		ReadTimeout:    30 * time.Second,
		MaxHeaderBytes: 1 << 20,
	}
}
