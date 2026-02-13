package collector

import (
	"context"
	"sync"

	"hpilo-exporter/internal/redfish"
	"hpilo-exporter/internal/telemetry"

	"github.com/prometheus/client_golang/prometheus"
)

// Collector holds Prometheus metrics registry
type Collector struct {
	registry *prometheus.Registry
}

// New initializes a new Collector
func New() *Collector {
	r := prometheus.NewRegistry()
	telemetry.Register(r)

	return &Collector{registry: r}
}

// Registry returns the Prometheus registry
func (c *Collector) Registry() *prometheus.Registry {
	return c.registry
}

// CollectAll triggers all sub-collectors (RAID, sensors, etc.)
func (c *Collector) CollectAll(ctx context.Context, client *redfish.Client, host string) {
	var wg sync.WaitGroup

	wg.Add(1)
	go func() {
		defer wg.Done()
		_ = collectRaid(ctx, client, host, nil)
	}()

	// Additional collectors (temp, fans, NICs, power) can be added here

	wg.Wait()
}

// NOTE: Metrics are registered in raid.go
