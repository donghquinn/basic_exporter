package network

import (
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/testutil"
	psnet "github.com/shirou/gopsutil/v4/net"
)

type sample struct {
	counters []psnet.IOCountersStat
	err      error
}

func TestCollectorUpdate(t *testing.T) {
	tests := []struct {
		name         string
		giveInterval time.Duration
		giveSamples  []sample
		want         map[string]float64
		wantErr      string
	}{
		{
			name:         "first sample seeds cumulative counters",
			giveInterval: 2 * time.Second,
			giveSamples: []sample{{counters: []psnet.IOCountersStat{
				{BytesRecv: 100, BytesSent: 200},
			}}},
			want: map[string]float64{
				"network_receive_bytes_total":       100,
				"network_transmit_bytes_total":      200,
				"network_receive_bytes_per_second":  0,
				"network_transmit_bytes_per_second": 0,
			},
		},
		{
			name:         "second sample computes delta and bandwidth",
			giveInterval: 2 * time.Second,
			giveSamples: []sample{
				{counters: []psnet.IOCountersStat{{BytesRecv: 100, BytesSent: 200}}},
				{counters: []psnet.IOCountersStat{{BytesRecv: 300, BytesSent: 500}}},
			},
			want: map[string]float64{
				"network_receive_bytes_total":       300,
				"network_transmit_bytes_total":      500,
				"network_receive_bytes_per_second":  100,
				"network_transmit_bytes_per_second": 150,
			},
		},
		{
			name:         "counter decrease is ignored for that direction",
			giveInterval: time.Second,
			giveSamples: []sample{
				{counters: []psnet.IOCountersStat{{BytesRecv: 100, BytesSent: 200}}},
				{counters: []psnet.IOCountersStat{{BytesRecv: 50, BytesSent: 300}}},
			},
			want: map[string]float64{
				"network_receive_bytes_total":       100,
				"network_transmit_bytes_total":      300,
				"network_receive_bytes_per_second":  0,
				"network_transmit_bytes_per_second": 100,
			},
		},
		{
			name:         "ioCounters error",
			giveInterval: time.Second,
			giveSamples:  []sample{{err: errors.New("permission denied")}},
			wantErr:      "read network counters",
		},
		{
			name:         "no interfaces returned",
			giveInterval: time.Second,
			giveSamples:  []sample{{counters: nil}},
			wantErr:      "no interfaces returned",
		},
		{
			name:         "invalid interval",
			giveInterval: 0,
			giveSamples:  []sample{{counters: []psnet.IOCountersStat{{BytesRecv: 1}}}},
			wantErr:      "invalid network sampling interval",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := NewCollector()
			var err error
			for _, s := range tt.giveSamples {
				c.ioCounters = func(bool) ([]psnet.IOCountersStat, error) { return s.counters, s.err }
				err = c.Update(tt.giveInterval)
				if err != nil {
					break
				}
			}

			if tt.wantErr == "" {
				if err != nil {
					t.Fatalf("Update() unexpected error: %v", err)
				}
			} else {
				if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
					t.Fatalf("Update() error = %v, want substring %q", err, tt.wantErr)
				}
			}

			metrics := map[string]prometheus.Collector{
				"network_receive_bytes_total":       c.netRecv,
				"network_transmit_bytes_total":      c.netSent,
				"network_receive_bytes_per_second":  c.recvBps,
				"network_transmit_bytes_per_second": c.sentBps,
			}
			for name, metric := range metrics {
				want := tt.want[name]
				if got := testutil.ToFloat64(metric); got != want {
					t.Errorf("%s = %v, want %v", name, got, want)
				}
			}
		})
	}
}

func TestCollectorDescribeCollect(t *testing.T) {
	reg := prometheus.NewRegistry()
	reg.MustRegister(NewCollector())

	families, err := reg.Gather()
	if err != nil {
		t.Fatalf("Gather() unexpected error: %v", err)
	}
	if len(families) != 4 {
		t.Fatalf("Gather() returned %d metric families, want 4", len(families))
	}
}
