package config

import (
	"strings"
	"testing"
)

func TestLoad(t *testing.T) {
	t.Setenv("APP_HOST", "127.0.0.1")
	t.Setenv("APP_PORT", "9100")
	t.Setenv("METRICS_INTERVAL", "5")

	got, err := Load()
	if err != nil {
		t.Fatalf("Load() unexpected error: %v", err)
	}

	want := &AppConfig{Host: "127.0.0.1", Port: 9100, Interval: 5}
	if *got != *want {
		t.Errorf("Load() = %+v, want %+v", *got, *want)
	}
}

func TestLoadInvalidEnv(t *testing.T) {
	t.Setenv("APP_PORT", "not-a-number")

	if _, err := Load(); err == nil {
		t.Fatal("Load() expected error for invalid APP_PORT, got nil")
	}
}

func TestAppConfigValidate(t *testing.T) {
	tests := []struct {
		name    string
		give    AppConfig
		wantErr string
	}{
		{
			name: "valid",
			give: AppConfig{Host: "0.0.0.0", Port: 9468, Interval: 1},
		},
		{
			name:    "empty host",
			give:    AppConfig{Host: "", Port: 9468, Interval: 1},
			wantErr: "APP_HOST",
		},
		{
			name:    "zero port",
			give:    AppConfig{Host: "0.0.0.0", Port: 0, Interval: 1},
			wantErr: "APP_PORT",
		},
		{
			name:    "port too large",
			give:    AppConfig{Host: "0.0.0.0", Port: 65536, Interval: 1},
			wantErr: "APP_PORT",
		},
		{
			name:    "zero interval",
			give:    AppConfig{Host: "0.0.0.0", Port: 9468, Interval: 0},
			wantErr: "METRICS_INTERVAL",
		},
		{
			name:    "negative interval",
			give:    AppConfig{Host: "0.0.0.0", Port: 9468, Interval: -2},
			wantErr: "METRICS_INTERVAL",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.give.Validate()
			if tt.wantErr == "" {
				if err != nil {
					t.Fatalf("Validate() unexpected error: %v", err)
				}
				return
			}
			if err == nil {
				t.Fatalf("Validate() expected error containing %q, got nil", tt.wantErr)
			}
			if !strings.Contains(err.Error(), tt.wantErr) {
				t.Errorf("Validate() error = %q, want substring %q", err.Error(), tt.wantErr)
			}
		})
	}
}
