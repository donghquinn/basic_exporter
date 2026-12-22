# Basic Exporter

[![Go Tests](https://github.com/donghquinn/basic_exporter/actions/workflows/test.yml/badge.svg)](https://github.com/donghquinn/basic_exporter/actions/workflows/test.yml)
[![Coverage](https://codecov.io/gh/donghquinn/basic_exporter/graph/badge.svg)](https://codecov.io/gh/donghquinn/basic_exporter)

A small Prometheus exporter for host system and network metrics. It samples
memory, CPU, load average, and aggregate network counters on a configurable
interval and serves them from `/metrics`.

## Getting Started

Run locally (Go 1.27+):

```sh
cp example.env .env
set -a; . ./.env; set +a
go run ./cmd
```

Then scrape it:

```sh
curl http://localhost:9468/metrics
```

With Docker Compose:

```sh
cp example.env .env
docker compose up --build
```

`docker-compose.yml` exposes container port `9468` on host port `9468` and
passes `.env` via `env_file`. Configuration is read from process environment
variables; the binary does not load a `.env` file itself.

## Configuration

| Variable           | Default   | Description                                        |
| ------------------ | --------- | -------------------------------------------------- |
| `APP_HOST`         | `0.0.0.0` | Interface address to bind.                         |
| `APP_PORT`         | `9468`    | Port to listen on (`1`-`65535`).                    |
| `METRICS_INTERVAL` | `1`       | Sampling interval in seconds (must be positive).   |

Invalid values fail fast at startup with a descriptive error. The exporter
shuts down gracefully on `SIGINT` or `SIGTERM`.

## Metrics

All metrics are registered in a private Prometheus registry and exposed only at
`/metrics` using the Prometheus text exposition format.

| Name                                  | Type    | Description                                           |
| ------------------------------------- | ------- | ----------------------------------------------------- |
| `memory_total_bytes`                  | Gauge   | Total physical memory in bytes.                       |
| `memory_used_bytes`                   | Gauge   | Used memory in bytes.                                 |
| `memory_available_bytes`              | Gauge   | Available memory in bytes.                            |
| `memory_usage_percent`                | Gauge   | Memory usage percentage.                              |
| `cpu_usage_percent`                   | Gauge   | Total CPU usage percentage since the previous sample. |
| `load1`                               | Gauge   | 1 minute load average.                                |
| `load5`                               | Gauge   | 5 minutes load average.                               |
| `load15`                              | Gauge   | 15 minutes load average.                              |
| `network_receive_bytes_total`         | Counter | Total bytes received across all interfaces.           |
| `network_transmit_bytes_total`        | Counter | Total bytes sent across all interfaces.               |
| `network_receive_bytes_per_second`    | Gauge   | Current receive bandwidth in bytes per second.        |
| `network_transmit_bytes_per_second`   | Gauge   | Current transmit bandwidth in bytes per second.       |

Network bandwidth is derived from successive OS counter snapshots. The first
sample seeds the byte counters with the cumulative values reported by the OS
and leaves the bandwidth gauges at `0`; bandwidth values become available on
the second sample (after two intervals). Counter decreases for an individual
direction (for example after an interface reset) are ignored for that sample.
System and network collection errors are logged without stopping sampling.

## Build and Deploy

Compile a Linux amd64 binary with `./build.sh`, or build for the current
platform:

```sh
go build -o basic_exporter ./cmd
./basic_exporter
```

The `Dockerfile` uses a multi-stage static build and runs as a non-root user.
`USER_ID` and `GROUP_ID` build arguments can override the runtime UID/GID.

## Project Layout

```text
cmd/main.go               Entry point, HTTP server, graceful shutdown
internal/config/          Environment variable parsing and validation
internal/metrics/         Prometheus registry and sampling scheduler
internal/system/          Memory, CPU, and load average collector
internal/network/         Network counter and bandwidth collector
```

## CI

- `test.yml` runs `go vet`, `go build`, and `go test -race -shuffle=on` with coverage on Go `1.27` and `stable`, then uploads `coverage.out` to Codecov using GitHub OIDC (`id-token: write`). No `CODECOV_TOKEN` secret is needed; authorize the repository with the Codecov GitHub App once so OIDC uploads are accepted.
- `govulncheck.yml` runs `govulncheck ./...` on pushes, pull requests, and weekly.

Run `go vet ./...` and `go test -race ./...` locally to verify changes.

## License

GPL-3.0 — see [LICENSE](./LICENSE).
