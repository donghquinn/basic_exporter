package main

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"org.donghyuns.com/exporter/basic/internal/config"
)

func TestNewServer(t *testing.T) {
	tests := []struct {
		name     string
		give     config.AppConfig
		wantAddr string
	}{
		{
			name:     "ipv4",
			give:     config.AppConfig{Host: "127.0.0.1", Port: 9468},
			wantAddr: "127.0.0.1:9468",
		},
		{
			name:     "ipv6",
			give:     config.AppConfig{Host: "::1", Port: 9468},
			wantAddr: "[::1]:9468",
		},
	}

	handler := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	})

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			srv := newServer(&tt.give, handler)
			if srv.Addr != tt.wantAddr {
				t.Errorf("Addr = %q, want %q", srv.Addr, tt.wantAddr)
			}

			rec := httptest.NewRecorder()
			srv.Handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/metrics", nil))
			if rec.Code != http.StatusNoContent {
				t.Errorf("GET /metrics status = %d, want %d", rec.Code, http.StatusNoContent)
			}

			rec = httptest.NewRecorder()
			srv.Handler.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/other", nil))
			if rec.Code != http.StatusNotFound {
				t.Errorf("GET /other status = %d, want %d", rec.Code, http.StatusNotFound)
			}
		})
	}
}
