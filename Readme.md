# hpilo-exporter (Enterprise Edition)

Production-grade Prometheus exporter for HPE iLO (Redfish).

## Features

- Redfish session login (token-based)
- Circuit breaker protection
- TTL cache
- Parallel collectors
- SmartArray RAID deep telemetry
- SSD wear monitoring
- RAID rebuild tracking
- Controller cache health
- Prometheus self-metrics

## Build

```bash
go mod tidy
go build ./cmd/exporter

# Simple HTTP scrape
./exporter \
  -ilo.host=ilo1.example.com \
  -ilo.user=admin \
  -ilo.pass=secret

# HTTPS with self-signed certificate
./exporter \
  -web.listen-address=":9443" \
  -web.tls-cert-file="server.crt" \
  -web.tls-key-file="server.key" \
  -ilo.host=ilo1.example.com \
  -ilo.user=admin \
  -ilo.pass=secret

# HTTP with Basic Auth
./exporter \
  -web.basic-user=prometheus \
  -web.basic-pass=supersecret \
  -ilo.host=ilo1.example.com \
  -ilo.user=admin \
  -ilo.pass=secret

# HTTPS + Basic Auth
./exporter \
  -web.listen-address=":9443" \
  -web.tls-cert-file="server.crt" \
  -web.tls-key-file="server.key" \
  -web.basic-user=prometheus \
  -web.basic-pass=supersecret \
  -ilo.host=ilo1.example.com \
  -ilo.user=admin \
  -ilo.pass=secret


