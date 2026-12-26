---
title: OpenTelemetry Stack
weight: 1
---

The `observability/otel` module, imported as `otelstack`, configures zerohttp's
OpenTelemetry logs, traces, and metrics from one configuration block. It
combines the OTLP log handler, tracer, meter provider, HTTP server observer,
and metrics registry adapter used by the starter and example applications.

```shell
go get go.zerohttp.dev/contrib/observability/otel/v2
```

## Usage

```go
import (
    "context"
    "time"

    otelstack "go.zerohttp.dev/contrib/observability/otel/v2"
    zh "go.zerohttp.dev/zerohttp/v2"
    "go.zerohttp.dev/zerohttp/v2/metrics"
    "go.zerohttp.dev/zerohttp/v2/middleware/tracer"
)

stack, err := otelstack.New(context.Background(), otelstack.Config{
    Enabled:        true,
    ServiceName:    "orders",
    Protocol:       "grpc",
    Endpoint:       "localhost:4317",
    Insecure:       true,
    ExportInterval: 5 * time.Second,
})
if err != nil {
    log.Fatal(err)
}
defer stack.Close()

app := zh.New(zh.Config{
    Logger: stack.Logger,
    Tracer: tracer.Config{TracerField: stack.Tracer},
    Metrics: metrics.Config{
        Enabled:  new(true),
        Observer: stack.Observer,
    },
})
app.Use(metrics.RegistryMiddleware(stack.Registry))
```

`stack.Logger` writes trace-correlated JSON logs and, when enabled, also sends
each record through the OTLP log exporter. `stack.Tracer` is assigned to
`zh.Config.Tracer` so `zh.New` installs the tracing middleware automatically.
`stack.Observer` activates the metrics middleware in observer-only mode: it
records standard OpenTelemetry HTTP server metrics without creating a default
registry or a `/metrics` server.

`stack.Registry` lets handlers and middleware record custom metrics through
zerohttp's registry API in the same OTLP pipeline.
`metrics.RegistryMiddleware` is a core helper that puts this registry in the
request context, where `metrics.GetRegistry(r.Context())` and
`metrics.BindContext` can retrieve it. The adapter ignores the built-in HTTP
metric names, so the observer remains their single producer.

If you also want the core metrics server and `/metrics` exposition, pass
`Registry: stack.Registry` in `metrics.Config`; the built-in metrics middleware
then stores the registry in request contexts, so `RegistryMiddleware` is not
needed.

## Disabled mode

With `Enabled: false`, `New` creates only a trace-correlated JSON logger
writing to `LogWriter`, or `os.Stdout` when `LogWriter` is nil. No log, trace,
or metric providers are started, and `Tracer`, `Observer`, `Registry`, and
`MeterProvider` are nil. This lets an application keep structured JSON logs
while leaving OpenTelemetry export off.

## Configuration

| Field | Default | Description |
|---|---|---|
| `Enabled` | false | Start OTLP log, trace, and metric exporters; false creates only the JSON logger |
| `ServiceName` | required when enabled | `service.name` resource attribute |
| `ServiceInstanceID` | hostname, then `pid-<pid>` | `service.instance.id` resource attribute; replaces any value in `ResourceAttributes` |
| `Protocol` | `grpc` | OTLP transport, `grpc` or `http` (case-insensitive); empty defaults to `grpc`; other values return an error |
| `Endpoint` | exporter defaults | OTLP collector address in `host:port` form; empty uses `OTEL_EXPORTER_OTLP_*` environment variables or exporter defaults |
| `Insecure` | false | Disable TLS for OTLP exports |
| `ExportInterval` | SDK defaults | Batch export interval for logs, traces, and metrics; zero keeps each signal's default |
| `LogLevel` | `slog.LevelInfo` | Minimum level for the JSON logger and OTLP log records |
| `LogWriter` | `os.Stdout` | Destination for the JSON logger; nil uses stdout |
| `ResourceAttributes` | none | Additional attributes for the resource shared by logs, traces, and metrics |

Logs, traces, and metrics share one resource built from `ServiceName`,
`ServiceInstanceID`, and `ResourceAttributes`. `service.instance.id` defaults
to the hostname, falls back to `pid-<pid>` when the hostname is unavailable,
and replaces any `service.instance.id` supplied in `ResourceAttributes`. The ID
becomes the Prometheus `instance` label in collector setups, which lets
dashboards tell processes apart.

## Stack

| Field | Type | Description |
|---|---|---|
| `Logger` | `*slog.Logger` | Trace-correlated JSON logger, also exported over OTLP when enabled |
| `Tracer` | `trace.Tracer` | OTLP-backed zerohttp tracer; nil when disabled |
| `Observer` | `metrics.RequestObserver` | HTTP server metrics observer; nil when disabled |
| `Registry` | `metrics.Registry` | OTel-backed registry for custom metrics; nil when disabled |
| `MeterProvider` | `metric.MeterProvider` | OTLP-backed meter provider; nil when disabled |

`New` returns the stack or an error. If setup fails after creating one or more
providers, `New` shuts them down before returning the error.

`Shutdown(ctx)` flushes and stops the providers, is idempotent, and returns the
same joined error on repeated calls. A nil stack is a no-op. `Close()` calls
`Shutdown` with a 5 second timeout and is also idempotent. Call either during
application shutdown. Both are safe in disabled mode, where there are no
providers to stop.

## API reference

[`observability/otel` on pkg.go.dev](https://pkg.go.dev/go.zerohttp.dev/contrib/observability/otel/v2)
