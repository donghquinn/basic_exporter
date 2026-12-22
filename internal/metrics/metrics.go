// Package metrics registers Prometheus collectors and drives periodic sampling.
package metrics

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"time"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	"org.donghyuns.com/exporter/basic/internal/network"
	"org.donghyuns.com/exporter/basic/internal/system"
)

// Scheduler owns a private Prometheus registry and the collectors registered
// with it. A dedicated registry avoids duplicate-registration panics and keeps
// the /metrics handler independent of process-global state.
type Scheduler struct {
	registry *prometheus.Registry
	system   *system.Collector
	network  *network.Collector
	interval time.Duration
}

// NewScheduler creates a scheduler that samples system and network metrics
// every interval. It returns an error if interval is not positive.
func NewScheduler(interval time.Duration) (*Scheduler, error) {
	if interval <= 0 {
		return nil, fmt.Errorf("invalid sampling interval: %s", interval)
	}

	sys := system.NewCollector()
	net := network.NewCollector()

	registry := prometheus.NewRegistry()
	registry.MustRegister(sys, net)

	return &Scheduler{
		registry: registry,
		system:   sys,
		network:  net,
		interval: interval,
	}, nil
}

// Handler returns an HTTP handler that serves the scheduler's registry in the
// Prometheus text exposition format.
func (s *Scheduler) Handler() http.Handler {
	return promhttp.HandlerFor(s.registry, promhttp.HandlerOpts{})
}

// Run samples metrics on every tick until ctx is canceled. Sampling errors are
// logged and do not stop the loop.
func (s *Scheduler) Run(ctx context.Context) error {
	ticker := time.NewTicker(s.interval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return nil
		case <-ticker.C:
			s.sample()
		}
	}
}

func (s *Scheduler) sample() {
	if err := s.system.Update(); err != nil {
		slog.Error("update system metrics", "error", err)
	}
	if err := s.network.Update(s.interval); err != nil {
		slog.Error("update network metrics", "error", err)
	}
}
