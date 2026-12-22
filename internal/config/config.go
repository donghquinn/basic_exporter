// Package config loads and validates the exporter's runtime configuration
// from environment variables.
package config

import (
	"fmt"

	"github.com/caarlos0/env/v11"
)

// AppConfig holds the settings used to start the exporter.
type AppConfig struct {
	Host     string `env:"APP_HOST" envDefault:"0.0.0.0"`
	Port     int    `env:"APP_PORT" envDefault:"9468"`
	Interval int    `env:"METRICS_INTERVAL" envDefault:"1"`
}

// Load parses environment variables into AppConfig and validates the result.
func Load() (*AppConfig, error) {
	var cfg AppConfig
	if err := env.Parse(&cfg); err != nil {
		return nil, fmt.Errorf("parse environment variables: %w", err)
	}
	if err := cfg.Validate(); err != nil {
		return nil, err
	}
	return &cfg, nil
}

// Validate reports whether the configuration can safely start the sampler and
// HTTP server. METRICS_INTERVAL must be positive because time.NewTicker panics
// on a non-positive duration.
func (c *AppConfig) Validate() error {
	if c.Host == "" {
		return fmt.Errorf("invalid config: APP_HOST must not be empty")
	}
	if c.Port < 1 || c.Port > 65535 {
		return fmt.Errorf("invalid config: APP_PORT %d out of range 1-65535", c.Port)
	}
	if c.Interval < 1 {
		return fmt.Errorf("invalid config: METRICS_INTERVAL %d must be positive", c.Interval)
	}
	return nil
}
