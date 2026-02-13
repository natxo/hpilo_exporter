package main

import (
	"context"
	"crypto/tls"
	"flag"
	"log"
	"net/http"
	"os"
	"time"

	"hpilo-exporter/internal/collector"
	"hpilo-exporter/internal/redfish"

	"github.com/prometheus/client_golang/prometheus/promhttp"
)

func main() {
	var (
		listenAddress = flag.String("web.listen-address", ":9416", "Address to listen on for web interface and telemetry.")
		metricsPath   = flag.String("web.telemetry-path", "/metrics", "Path under which to expose metrics.")
		targetHost    = flag.String("ilo.host", "", "iLO hostname or IP to scrape (required).")
		username      = flag.String("ilo.user", "", "iLO username (required).")
		password      = flag.String("ilo.pass", "", "iLO password (required).")
		insecureTLS   = flag.Bool("insecure", true, "Disable TLS verification for iLO host.")
		scrapeTimeout = flag.Duration("scrape.timeout", 10*time.Second, "Scrape timeout for iLO host.")

		// TLS / authentication flags for Prometheus scraping
		tlsCert   = flag.String("web.tls-cert-file", "", "Path to TLS certificate file for HTTPS.")
		tlsKey    = flag.String("web.tls-key-file", "", "Path to TLS key file for HTTPS.")
		basicUser = flag.String("web.basic-user", "", "Username for basic auth on /metrics.")
		basicPass = flag.String("web.basic-pass", "", "Password for basic auth on /metrics.")
	)
	flag.Parse()

	if *targetHost == "" || *username == "" || *password == "" {
		flag.Usage()
		os.Exit(1)
	}

	// Initialize Redfish client
	ctx, cancel := context.WithTimeout(context.Background(), *scrapeTimeout)
	defer cancel()

	client := redfish.New(*targetHost, *username, *password)
	if *insecureTLS {
		// TLS verification already disabled in client
	}

	if err := client.Login(ctx); err != nil {
		log.Fatalf("Error logging into iLO host %s: %v", *targetHost, err)
	}

	// Initialize collector
	c := collector.New()

	// Prepare Prometheus handler
	promHandler := promhttp.HandlerFor(c.Registry(), promhttp.HandlerOpts{})

	// Wrap handler with Basic Auth and pre-scrape
	http.Handle(*metricsPath, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Basic Auth
		if *basicUser != "" && *basicPass != "" {
			user, pass, ok := r.BasicAuth()
			if !ok || user != *basicUser || pass != *basicPass {
				w.Header().Set("WWW-Authenticate", `Basic realm="hpilo-exporter"`)
				w.WriteHeader(http.StatusUnauthorized)
				w.Write([]byte("Unauthorized\n"))
				return
			}
		}

		// Pre-scrape before Prometheus reads metrics
		ctx, cancel := context.WithTimeout(r.Context(), *scrapeTimeout)
		defer cancel()
		c.CollectAll(ctx, client, *targetHost)

		// Serve metrics
		promHandler.ServeHTTP(w, r)
	}))

	log.Printf("Starting hpilo-exporter on %s (TLS: %v), scraping %s", *listenAddress, *tlsCert != "", *targetHost)

	server := &http.Server{
		Addr: *listenAddress,
		TLSConfig: &tls.Config{
			MinVersion: tls.VersionTLS12,
		},
	}

	// Start HTTP or HTTPS server
	if *tlsCert != "" && *tlsKey != "" {
		log.Fatal(server.ListenAndServeTLS(*tlsCert, *tlsKey))
	} else {
		log.Fatal(server.ListenAndServe())
	}
}
