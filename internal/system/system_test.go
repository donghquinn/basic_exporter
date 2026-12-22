package system

import (
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/testutil"
	"github.com/shirou/gopsutil/v4/load"
	"github.com/shirou/gopsutil/v4/mem"
)

func TestCollectorUpdate(t *testing.T) {
	tests := []struct {
		name        string
		giveVM      *mem.VirtualMemoryStat
		giveVMErr   error
		giveCPU     []float64
		giveCPUErr  error
		giveLoad    *load.AvgStat
		giveLoadErr error
		want        map[string]float64
		wantErr     string
	}{
		{
			name:     "all sources succeed",
			giveVM:   &mem.VirtualMemoryStat{Total: 1000, Used: 400, Available: 600, UsedPercent: 40},
			giveCPU:  []float64{12.5},
			giveLoad: &load.AvgStat{Load1: 1.1, Load5: 2.2, Load15: 3.3},
			want: map[string]float64{
				"memory_total_bytes":     1000,
				"memory_used_bytes":      400,
				"memory_available_bytes": 600,
				"memory_usage_percent":   40,
				"cpu_usage_percent":      12.5,
				"load1":                  1.1,
				"load5":                  2.2,
				"load15":                 3.3,
			},
		},
		{
			name:      "partial failure still updates other metrics",
			giveVMErr: errors.New("memory unavailable"),
			giveCPU:   []float64{7},
			giveLoad:  &load.AvgStat{Load1: 0.5},
			want: map[string]float64{
				"cpu_usage_percent": 7,
				"load1":             0.5,
			},
			wantErr: "read virtual memory",
		},
		{
			name:     "empty cpu result is ignored",
			giveVM:   &mem.VirtualMemoryStat{Total: 10},
			giveCPU:  nil,
			giveLoad: &load.AvgStat{},
			want: map[string]float64{
				"memory_total_bytes": 10,
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := NewCollector()
			c.virtualMemory = func() (*mem.VirtualMemoryStat, error) { return tt.giveVM, tt.giveVMErr }
			c.cpuPercent = func(time.Duration, bool) ([]float64, error) { return tt.giveCPU, tt.giveCPUErr }
			c.loadAvg = func() (*load.AvgStat, error) { return tt.giveLoad, tt.giveLoadErr }

			err := c.Update()
			if tt.wantErr == "" {
				if err != nil {
					t.Fatalf("Update() unexpected error: %v", err)
				}
			} else {
				if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
					t.Fatalf("Update() error = %v, want substring %q", err, tt.wantErr)
				}
			}

			gauges := map[string]prometheus.Gauge{
				"memory_total_bytes":     c.memoryTotal,
				"memory_used_bytes":      c.memoryUsed,
				"memory_available_bytes": c.memoryAvailable,
				"memory_usage_percent":   c.memoryUsagePercent,
				"cpu_usage_percent":      c.cpuUsage,
				"load1":                  c.load1,
				"load5":                  c.load5,
				"load15":                 c.load15,
			}
			for name, gauge := range gauges {
				want := tt.want[name]
				if got := testutil.ToFloat64(gauge); got != want {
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
	if len(families) != 8 {
		t.Fatalf("Gather() returned %d metric families, want 8", len(families))
	}
}
