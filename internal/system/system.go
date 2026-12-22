// Package system collects host memory, CPU, and load average metrics.
package system

import (
	"errors"
	"fmt"
	"time"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/shirou/gopsutil/v4/cpu"
	"github.com/shirou/gopsutil/v4/load"
	"github.com/shirou/gopsutil/v4/mem"
)

type (
	virtualMemoryFunc func() (*mem.VirtualMemoryStat, error)
	cpuPercentFunc    func(time.Duration, bool) ([]float64, error)
	loadAvgFunc       func() (*load.AvgStat, error)
)

// Collector owns the system metric descriptors and the last sampled values.
// It implements prometheus.Collector so a registry can register it as one unit.
type Collector struct {
	memoryTotal        prometheus.Gauge
	memoryUsed         prometheus.Gauge
	memoryAvailable    prometheus.Gauge
	memoryUsagePercent prometheus.Gauge
	cpuUsage           prometheus.Gauge
	load1              prometheus.Gauge
	load5              prometheus.Gauge
	load15             prometheus.Gauge

	virtualMemory virtualMemoryFunc
	cpuPercent    cpuPercentFunc
	loadAvg       loadAvgFunc
}

var _ prometheus.Collector = (*Collector)(nil)

// NewCollector creates a system collector backed by gopsutil. Sampling happens
// only when Update is called; Collect publishes the most recent values.
func NewCollector() *Collector {
	return &Collector{
		memoryTotal: prometheus.NewGauge(prometheus.GaugeOpts{
			Name: "memory_total_bytes",
			Help: "Total physical memory in bytes.",
		}),
		memoryUsed: prometheus.NewGauge(prometheus.GaugeOpts{
			Name: "memory_used_bytes",
			Help: "Used memory in bytes.",
		}),
		memoryAvailable: prometheus.NewGauge(prometheus.GaugeOpts{
			Name: "memory_available_bytes",
			Help: "Available memory in bytes.",
		}),
		memoryUsagePercent: prometheus.NewGauge(prometheus.GaugeOpts{
			Name: "memory_usage_percent",
			Help: "Memory usage percentage.",
		}),
		cpuUsage: prometheus.NewGauge(prometheus.GaugeOpts{
			Name: "cpu_usage_percent",
			Help: "Total CPU usage percentage.",
		}),
		load1: prometheus.NewGauge(prometheus.GaugeOpts{
			Name: "load1",
			Help: "1 minute load average.",
		}),
		load5: prometheus.NewGauge(prometheus.GaugeOpts{
			Name: "load5",
			Help: "5 minutes load average.",
		}),
		load15: prometheus.NewGauge(prometheus.GaugeOpts{
			Name: "load15",
			Help: "15 minutes load average.",
		}),
		virtualMemory: mem.VirtualMemory,
		cpuPercent:    cpu.Percent,
		loadAvg:       load.Avg,
	}
}

// Update samples memory, CPU, and load average from the host. A failure in one
// source does not prevent the other sources from updating; all errors are
// joined and returned. CPU usage is sampled with a zero interval, which reports
// the percentage since the previous call.
func (c *Collector) Update() error {
	var errs []error

	vmStat, err := c.virtualMemory()
	if err != nil {
		errs = append(errs, fmt.Errorf("read virtual memory: %w", err))
	} else {
		c.memoryTotal.Set(float64(vmStat.Total))
		c.memoryUsed.Set(float64(vmStat.Used))
		c.memoryAvailable.Set(float64(vmStat.Available))
		c.memoryUsagePercent.Set(vmStat.UsedPercent)
	}

	cpuPercents, err := c.cpuPercent(0, false)
	if err != nil {
		errs = append(errs, fmt.Errorf("read cpu percent: %w", err))
	} else if len(cpuPercents) > 0 {
		c.cpuUsage.Set(cpuPercents[0])
	}

	loadStat, err := c.loadAvg()
	if err != nil {
		errs = append(errs, fmt.Errorf("read load average: %w", err))
	} else {
		c.load1.Set(loadStat.Load1)
		c.load5.Set(loadStat.Load5)
		c.load15.Set(loadStat.Load15)
	}

	return errors.Join(errs...)
}

// Describe implements prometheus.Collector.
func (c *Collector) Describe(ch chan<- *prometheus.Desc) {
	c.memoryTotal.Describe(ch)
	c.memoryUsed.Describe(ch)
	c.memoryAvailable.Describe(ch)
	c.memoryUsagePercent.Describe(ch)
	c.cpuUsage.Describe(ch)
	c.load1.Describe(ch)
	c.load5.Describe(ch)
	c.load15.Describe(ch)
}

// Collect implements prometheus.Collector.
func (c *Collector) Collect(ch chan<- prometheus.Metric) {
	c.memoryTotal.Collect(ch)
	c.memoryUsed.Collect(ch)
	c.memoryAvailable.Collect(ch)
	c.memoryUsagePercent.Collect(ch)
	c.cpuUsage.Collect(ch)
	c.load1.Collect(ch)
	c.load5.Collect(ch)
	c.load15.Collect(ch)
}
