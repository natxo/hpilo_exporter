package telemetry

import "github.com/prometheus/client_golang/prometheus"

var (
	// Scrape duration histogram
	ScrapeDuration = prometheus.NewHistogram(
		prometheus.HistogramOpts{
			Name: "hpilo_scrape_duration_seconds",
			Help: "Exporter scrape duration in seconds",
		},
	)

	// Total scrape errors counter
	ScrapeErrors = prometheus.NewCounter(
		prometheus.CounterOpts{
			Name: "hpilo_scrape_errors_total",
			Help: "Total number of scrape errors",
		},
	)
)

// Register metrics with Prometheus registry
func Register(r *prometheus.Registry) {
	r.MustRegister(ScrapeDuration, ScrapeErrors)
}
