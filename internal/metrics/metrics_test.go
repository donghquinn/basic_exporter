package metrics

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestNewScheduler(t *testing.T) {
	tests := []struct {
		name    string
		give    time.Duration
		wantErr bool
	}{
		{name: "positive interval", give: time.Second},
		{name: "zero interval", give: 0, wantErr: true},
		{name: "negative interval", give: -time.Second, wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := NewScheduler(tt.give)
			if tt.wantErr {
				if err == nil {
					t.Fatal("NewScheduler() expected error, got nil")
				}
				return
			}
			if err != nil {
				t.Fatalf("NewScheduler() unexpected error: %v", err)
			}
			if got == nil {
				t.Fatal("NewScheduler() returned nil scheduler")
			}
		})
	}
}

func TestSchedulerHandler(t *testing.T) {
	s, err := NewScheduler(time.Second)
	if err != nil {
		t.Fatalf("NewScheduler() unexpected error: %v", err)
	}

	rec := httptest.NewRecorder()
	s.Handler().ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/metrics", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("GET /metrics status = %d, want %d", rec.Code, http.StatusOK)
	}

	body := rec.Body.String()
	for _, name := range []string{
		"memory_total_bytes",
		"cpu_usage_percent",
		"load1",
		"network_receive_bytes_total",
		"network_receive_bytes_per_second",
	} {
		if !strings.Contains(body, name) {
			t.Errorf("GET /metrics body missing %q", name)
		}
	}
}

func TestSchedulerRunStopsOnCancel(t *testing.T) {
	s, err := NewScheduler(10 * time.Millisecond)
	if err != nil {
		t.Fatalf("NewScheduler() unexpected error: %v", err)
	}

	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() {
		done <- s.Run(ctx)
	}()

	time.Sleep(30 * time.Millisecond)
	cancel()

	select {
	case err := <-done:
		if err != nil {
			t.Fatalf("Run() unexpected error: %v", err)
		}
	case <-time.After(time.Second):
		t.Fatal("Run() did not stop after context cancellation")
	}
}
