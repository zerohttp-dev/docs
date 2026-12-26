---
title: Starter
weight: 7
---

[`zerohttp-starter`](https://github.com/zerohttp-dev/starter) is a minimal,
production-shaped REST API built with zerohttp. Use it as a template: keep the
wiring, replace the widget domain with yours.

## Features

- Typed handlers with request validation and RFC 9457 Problem Details
- OpenAPI 3.1 generated from the handlers at `/api/openapi.json`
- TOML, environment, and flag configuration with defaults
- Structured JSON logs with `trace_id` and `span_id` correlation
- Optional OpenTelemetry logs, metrics, and traces over OTLP/gRPC or OTLP/HTTP
- HTTP RED metrics from standard OpenTelemetry semantic conventions, plus body sizes and active requests
- Kubernetes-style `/livez`, `/readyz`, and `/startupz` probes
- Optional `/debug/pprof` with basic auth credentials from configuration; generated passwords are not logged
- Compression on by default
- Request bodies capped at 1 MiB by middleware
- Graceful shutdown on SIGINT and SIGTERM
- Distroless Docker image and a Grafana LGTM compose stack with a RED metrics dashboard, traces, and logs

## Requirements

Go 1.27 or later.

## Quick start

```shell
go run ./cmd/api
```

```shell
curl -s -X POST localhost:8080/api/widgets \
  -H 'Content-Type: application/json' -d '{"name":"hello"}'
curl -s localhost:8080/api/widgets
```

With the compose stack (app and Grafana LGTM):

```shell
docker compose up --build
```

Open http://localhost:3000 to view the provisioned RED metrics dashboard and
explore logs and traces. The stack requires no login and links logs and metrics
back to traces by `trace_id`. A named volume persists telemetry under `/data`;
this stack is intended for local development and demos.

## Configuration

Configuration is layered, in increasing priority: a TOML file, environment
variables, then command-line flags. See `config.example.toml` in the repository
for the file format. Environment variables use the `APP_` prefix, with dots
replaced by underscores, so `server.addr` reads `APP_SERVER_ADDR`.

Loading is provided by [`go.zerohttp.dev/config/v2`]({{< ref "/docs/config" >}}).
The struct in `internal/config/config.go` drives the flags and defaults, so a
new tagged field adds a setting without separate registration.

The config file is selected by `--config`, then `APP_CONFIG`, then a
`config.toml` searched in `.`, `/etc/app/`, and `$HOME/.config/app`. Without any
of those, defaults apply.

```shell
go run ./cmd/api --config config.example.toml
APP_SERVER_ADDR=127.0.0.1:8080 go run ./cmd/api --otel-enabled=true --otel-insecure=true
```

| Variable / flag | Default | Description |
| --- | --- | --- |
| `APP_SERVER_ADDR` / `--addr` | `:8080` | HTTP listen address |
| `APP_SERVER_SHUTDOWN_TIMEOUT` / `--shutdown-timeout` | `30s` | How long shutdown waits for in-flight requests |
| `APP_SERVER_COMPRESS_ENABLED` / `--compress-enabled` | `true` | Compress responses |
| `APP_OTEL_ENABLED` / `--otel-enabled` | `false` | Enable OpenTelemetry logs, metrics, and traces |
| `APP_OTEL_SERVICE_NAME` / `--otel-service-name` | `app` | OpenTelemetry service name |
| `APP_OTEL_PROTOCOL` / `--otel-protocol` | `grpc` | OTLP transport (`grpc` or `http`) |
| `APP_OTEL_ENDPOINT` / `--otel-endpoint` | `localhost:4317` | OTLP collector address |
| `APP_OTEL_EXPORT_INTERVAL` / `--otel-export-interval` | `5s` | Batch export interval |
| `APP_OTEL_INSECURE` / `--otel-insecure` | `false` | Disable TLS for the collector |
| `APP_PPROF_ENABLED` / `--pprof-enabled` | `false` | Expose `/debug/pprof` |
| `APP_PPROF_USERNAME` / `--pprof-username` | none | pprof basic auth username |
| `APP_PPROF_PASSWORD` / `--pprof-password` | none | pprof basic auth password; generated passwords are not logged |

Flags accept both `--flag value` and `--flag=value` forms. Booleans are enabled
with `--flag` and disabled with `--flag=false`.

## Endpoints

| Method | Path | Description |
| --- | --- | --- |
| GET | `/api/widgets` | List widgets (`?limit=1..100`) |
| POST | `/api/widgets` | Create a widget |
| GET | `/api/widgets/{id}` | Get a widget |
| PATCH | `/api/widgets/{id}` | Rename a widget |
| DELETE | `/api/widgets/{id}` | Delete a widget |
| GET | `/api/openapi.json` | OpenAPI 3.1 document |
| GET | `/livez`, `/readyz`, `/startupz` | Health probes |

## Observability

The starter wires observability through the
[`observability/otel`]({{< ref "/docs/contrib/observability/otel" >}}) stack
helper, which builds the logger, tracer, HTTP metrics observer, and metrics
registry adapter from one configuration block.

Logs are always written to stdout as JSON, with `trace_id` and `span_id` added
when a request has an active span. When `otel.enabled` is true, the starter
also exports:

- logs over OTLP/gRPC or OTLP/HTTP
- standard OpenTelemetry HTTP server metrics over OTLP/gRPC or OTLP/HTTP,
  including request duration, request and response body sizes, and active
  requests
- traces over OTLP/gRPC or OTLP/HTTP

Logs, metrics, and traces share the configured export interval. When
`otel.protocol` is `http`, use collector port `4318` instead of the gRPC
default `4317`.

The starter does not expose a Prometheus `/metrics` endpoint. `compose.yaml`
sends all three signals to Grafana LGTM, which includes an OpenTelemetry
Collector, Prometheus, Tempo, Loki, and Grafana. The compose stack mounts a
custom dashboard provisioning file so only the bundled classic RED metrics
dashboard is loaded, hiding the image's JVM and native histogram dashboards.
It shows request rate, error rate, latency, and exemplar trace links.

The stack adds `service.instance.id` (the hostname, falling back to
`pid-<pid>`) to the OpenTelemetry resource so Prometheus populates the
`instance` label the dashboard filters on.

## Project layout

```text
cmd/api/              # main and dependency wiring
internal/api/          # server setup and route wiring
internal/api/handlers/  # widget handler and route registration
internal/models/       # internal widget model, DTOs, and conversions
internal/config/       # TOML/env/flag configuration
internal/store/        # data store interface and in-memory implementation
grafana/provisioning/  # Grafana dashboard provisioning for compose
```

The in-memory store is for the demo and tests. Implement `store.Store` with your
database and pass it through `api.Options.DataStore`.

## Using this starter

1. Change `config.AppName` in `internal/config/config.go` to rename the app
   across environment variables, config paths, OpenTelemetry service names,
   and the OpenAPI title. Then rename the module in `go.mod` and update the
   internal imports.
2. Replace the widget model in `internal/models`, the handler in
   `internal/api/handlers`, and the store with your domain.
3. Update the OpenAPI tag in `internal/api/server.go`; the title follows
   `config.AppName`. Set `APP_OTEL_SERVICE_NAME` or `otel.service_name` if
   the service needs a different OpenTelemetry service name.
4. Update the starter README.

## Development

```shell
make test     # race tests
make lint     # golangci-lint
make fmt      # gofumpt + goimports
make audit    # govulncheck
make run      # run the API
```

## Reference

- [zerohttp-starter on GitHub](https://github.com/zerohttp-dev/starter)
- [Config package]({{< ref "/docs/config" >}})
