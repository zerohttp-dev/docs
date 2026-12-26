---
title: OpenTelemetry Logs
weight: 1
---

The `log/otel/otlp` module creates an `slog.Handler` backed by an OpenTelemetry
`LoggerProvider` with OTLP gRPC or HTTP export.

To configure OTLP logs together with traces, metrics, and trace-correlated JSON
logging, use the [OpenTelemetry stack]({{< ref "/docs/contrib/observability/otel" >}})
helper.

```shell
go get go.zerohttp.dev/contrib/log/otel/otlp/v2
go get go.zerohttp.dev/contrib/middleware/tracer/otel/v2
```

## Usage

```go
import (
    "context"
    "log"
    "log/slog"
    "os"

    otlplog "go.zerohttp.dev/contrib/log/otel/otlp/v2"
    oteltracer "go.zerohttp.dev/contrib/middleware/tracer/otel/v2"
    zh "go.zerohttp.dev/zerohttp/v2"
    zlog "go.zerohttp.dev/zerohttp/v2/log"
)

otlpHandler, shutdown, err := otlplog.NewGRPC(context.Background(), otlplog.Config{
    ServiceName: "orders",
    Endpoint:    "localhost:4317",
    Insecure:    true,
    MinLevel:    slog.LevelInfo,
})
if err != nil {
    log.Fatal(err)
}

jsonHandler := slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
    Level: slog.LevelInfo,
})

// Only the JSON branch needs attribute injection. The OTLP branch receives
// TraceID and SpanID on the LogRecord from the SDK.
logger := slog.New(zlog.NewFanoutHandler(
    otlpHandler,
    zlog.NewTraceHandler(jsonHandler,
        zlog.WithTraceContextExtractor(oteltracer.TraceContextFromContext)),
))

app := zh.New(zh.Config{Logger: logger})
app.RegisterShutdownHook("otel-logs", shutdown)
```

The `oteltracer` helper is the OpenTelemetry tracer adapter from
`go.zerohttp.dev/contrib/middleware/tracer/otel/v2`. The snippet uses the
standard library `log` for `log.Fatal` and the core zerohttp `log` package as
`zlog` for the trace-aware handlers.

The handler filters records by `MinLevel` before export. `MinLevel` defaults to
`slog.LevelInfo` because its zero value is `slog.LevelInfo`; OpenTelemetry's log
SDK itself accepts every level.

## Trace context

When the record context already carries an active OpenTelemetry span, the
handler passes it through unchanged. Otherwise it calls
`TraceContextExtractor`, which defaults to
`trace.SpanContextFromContext`, and converts a valid zerohttp trace context to
an OpenTelemetry span context. This populates `TraceID`, `SpanID`, and
`TraceFlags` on OTLP log records for both OpenTelemetry tracers and zerohttp
tracers implementing `trace.SpanContextProvider`.

## Configuration

| Field | Default | Description |
|---|---|---|
| `ServiceName` | required unless `Resource` is set | `service.name` resource attribute |
| `Endpoint`, `EndpointURL` | exporter defaults | OTLP endpoint; `EndpointURL` takes precedence |
| `Insecure`, `TLSConfig` | TLS defaults | Mutually exclusive transport security settings |
| `Headers`, `Compression` | none | Export request headers and compression |
| `Resource` | built from service name | Shared resource; takes precedence over resource fields |
| `ResourceDetectors` | none | Additional resource detectors passed to `resource.New` |
| `ResourceAttributes` | none | Additional resource attributes |
| `ScopeName` | `zerohttp` | Instrumentation scope name |
| `MinLevel` | `slog.LevelInfo` | Minimum level exported |
| `ExportInterval`, `ExportTimeout` | SDK defaults | Batch export interval and timeout |
| `MaxQueueSize`, `MaxExportBatchSize` | SDK defaults | Batch queue and export size limits |
| `TraceContextExtractor` | `trace.SpanContextFromContext` | Fallback trace context source |
| `SetGlobalProvider` | false | Install the provider as `otel.GetLoggerProvider()` |

`NewGRPC` and `NewHTTP` return the handler, an idempotent shutdown function,
and an error. Pass a bounded context to the shutdown function during
application shutdown.

## API reference

[`log/otel/otlp` on pkg.go.dev](https://pkg.go.dev/go.zerohttp.dev/contrib/log/otel/otlp/v2)
