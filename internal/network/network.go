// Package network collects aggregate network byte counters and bandwidth.
package network

import (
	"errors"
	"fmt"
	"sync"
	"time"

	"github.com/prometheus/client_golang/prometheus"
	psnet "github.com/shirou/gopsutil/v4/net"
)

type ioCountersFunc func(bool) ([]psnet.IOCountersStat, error)

// Collector owns the network metric descriptors, the previous byte totals used
// to compute deltas, and a mutex that serializes updates. It implements
// prometheus.Collector so a registry can register it as one unit.
type Collector struct {
	netRecv    prometheus.Counter
	netSent    prometheus.Counter
	recvBps    prometheus.Gauge
	sentBps    prometheus.Gauge
	ioCounters ioCountersFunc

	mu       sync.Mutex
	hasPrev  bool
	prevRecv uint64
	prevSent uint64
}

var _ prometheus.Collector = (*Collector)(nil)

// NewCollector creates a network collector backed by gopsutil. Sampling happens
// only when Update is called; Collect publishes the most recent values.
func NewCollector() *Collector {
	return &Collector{
		netRecv: prometheus.NewCounter(prometheus.CounterOpts{
			Name: "network_receive_bytes_total",
			Help: "Total number of bytes received on all network interfaces",
		}),
		netSent: prometheus.NewCounter(prometheus.CounterOpts{
			Name: "network_transmit_bytes_total",
			Help: "Total number of bytes sent on all network interfaces",
		}),
		recvBps: prometheus.NewGauge(prometheus.GaugeOpts{
			Name: "network_receive_bytes_per_second",
			Help: "Current network receive bandwidth in bytes per second.",
		}),
		sentBps: prometheus.NewGauge(prometheus.GaugeOpts{
			Name: "network_transmit_bytes_per_second",
			Help: "Current network transmit bandwidth in bytes per second.",
		}),
		ioCounters: psnet.IOCounters,
	}
}

// Update samples the aggregate counters across all interfaces and converts the
// increase since the previous call into bytes per second using interval.
// The first call seeds the counters with the cumulative values reported by the
// OS and leaves the bandwidth gauges at zero; bandwidth becomes available on
// the second call. Counter decreases (for example after an interface reset) are
// ignored for that interval.
func (c *Collector) Update(interval time.Duration) error {
	if interval <= 0 {
		return fmt.Errorf("invalid network sampling interval: %s", interval)
	}

	counters, err := c.ioCounters(false)
	if err != nil {
		return fmt.Errorf("read network counters: %w", err)
	}
	if len(counters) == 0 {
		return errors.New("read network counters: no interfaces returned")
	}

	currentRecv := counters[0].BytesRecv
	currentSent := counters[0].BytesSent

	c.mu.Lock()
	defer c.mu.Unlock()

	if !c.hasPrev {
		c.netRecv.Add(float64(currentRecv))
		c.netSent.Add(float64(currentSent))
	} else {
		if currentRecv >= c.prevRecv {
			deltaRecv := currentRecv - c.prevRecv
			c.netRecv.Add(float64(deltaRecv))
			c.recvBps.Set(float64(deltaRecv) / interval.Seconds())
		}
		if currentSent >= c.prevSent {
			deltaSent := currentSent - c.prevSent
			c.netSent.Add(float64(deltaSent))
			c.sentBps.Set(float64(deltaSent) / interval.Seconds())
		}
	}

	c.prevRecv = currentRecv
	c.prevSent = currentSent
	c.hasPrev = true
	return nil
}

// Describe implements prometheus.Collector.
func (c *Collector) Describe(ch chan<- *prometheus.Desc) {
	c.netRecv.Describe(ch)
	c.netSent.Describe(ch)
	c.recvBps.Describe(ch)
	c.sentBps.Describe(ch)
}

// Collect implements prometheus.Collector.
func (c *Collector) Collect(ch chan<- prometheus.Metric) {
	c.netRecv.Collect(ch)
	c.netSent.Collect(ch)
	c.recvBps.Collect(ch)
	c.sentBps.Collect(ch)
}
