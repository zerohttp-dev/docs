---
title: OpenTelemetry Observer
weight: 1
---

The `metrics/otel` module records standard OpenTelemetry HTTP server metrics
for zerohttp requests:

| Instrument | Type | When |
|---|---|---|
| `http.server.request.duration` | Float64Histogram (seconds) | Always |
| `http.server.request.body.size` | Int64Histogram (bytes) | `RecordBodySize` |
| `http.server.response.body.size` | Int64Histogram (bytes) | `RecordBodySize` |
| `http.server.active_requests` | Int64UpDownCounter | `RecordActiveRequests` |

To configure this observer together with OTLP logs, traces, and the registry
adapter, use the [OpenTelemetry stack]({{< ref "/docs/contrib/observability/otel" >}})
helper.

Attributes follow the OpenTelemetry HTTP semantic conventions (v1.45.0):
`http.request.method`, `url.scheme`, `http.response.status_code`, `http.route`
when matched, `error.type` for 4xx and 5xx or committed-success panics, optional
`server.address` and `server.port` from configuration, and
`network.protocol.version` when known. `r.Host` is never used for server
address or port because it is client-controlled. `http.server.request.duration`
is Stable; the body size histograms and `http.server.active_requests` are
Development stability in this semantic-convention release.

```shell
go get go.zerohttp.dev/contrib/metrics/otel/v2
go get go.zerohttp.dev/contrib/metrics/otel/otlp/v2
```

## With the core metrics middleware

Pass the observer to `metrics.Config.Observer`. `zh.New` installs the metrics
middleware when `Enabled` is true and either `Registry` or `Observer` is set.

```go
provider, err := otlpmetrics.NewHTTP(ctx, otlpmetrics.Config{
    ServiceName: "orders",
    Endpoint:    "localhost:4318",
    Insecure:    true,
})
if err != nil {
    log.Fatal(err)
}

observer, err := otelmetrics.NewObserver(otelmetrics.Config{
    MeterProvider:        provider.MeterProvider,
    RecordBodySize:       true,
    RecordActiveRequests: true,
})
if err != nil {
    log.Fatal(err)
}

app := zh.New(zh.Config{
    Metrics: zhmetrics.Config{
        Enabled:  new(true),
        Observer: observer, // omit Registry for observer-only mode
    },
})
app.RegisterShutdownHook("otel-metrics", provider.Shutdown)
```

With `Enabled` true, `Registry` nil, and `Observer` set, the server runs in
observer-only mode and does not create a default registry or metrics server.
Observer-only setups do not use `Gather`; set `GatherReader: new(false)` in the
OTLP configuration to avoid attaching an unused manual reader. When you also
need core middleware metrics and `/metrics`, pass the registry adapter from
`metrics/otel/registry` as well and ignore the built-in HTTP metric names so
the same pipeline does not receive both naming schemes.

## Standalone middleware

Use `NewMiddleware` through `app.Use` when the observer hook is not used. It
accepts `RoutePattern` (usually `app.RoutePattern`), `ExcludedPaths`, and
`IncludedPaths`:

```go
mw, err := otelmetrics.NewMiddleware(otelmetrics.MiddlewareConfig{
    Config:       otelmetrics.Config{MeterProvider: provider.MeterProvider},
    RoutePattern: app.RoutePattern,
    ExcludedPaths: []string{"/health"},
})
if err != nil {
    log.Fatal(err)
}
app.Use(mw)
```

The middleware captures status, response size, route patterns, and panics,
then re-panics original panics after observing the request.

## Configuration

| Field | Default | Description |
|---|---|---|
| `MeterProvider` | global provider | Supplies instruments |
| `InstrumentationName` | `go.zerohttp.dev/contrib/metrics/otel/observer` | Instrumentation scope |
| `InstrumentationVersion` | empty | Instrumentation scope version |
| `SchemaURL` | semconv v1.45.0 | Instrumentation schema URL |
| `ServerAddress`, `ServerPort` | omitted | Explicit `server.address` and `server.port` |
| `TrustForwardedProto` | false | Trust `X-Forwarded-Proto` for `url.scheme` |
| `RecordBodySize` | false | Enable body size histograms |
| `RecordActiveRequests` | false | Enable active request tracking and lifecycle sessions |
| `DurationBuckets` | semconv defaults | Duration histogram buckets |
| `CustomAttributes` | nil | Extra attributes for duration and body size records |

`CustomAttributes` runs after the defaults, so it can override optional keys,
while `http.request.method` and `url.scheme` remain fixed. A panic in
`CustomAttributes` is recovered and logged and does not prevent the request
from completing.

## Exemplars

When the request context carries a sampled OpenTelemetry span, the observer
passes it to the instruments so the OpenTelemetry SDK can attach exemplars.
Zerohttp trace contexts from tracers implementing
`trace.SpanContextProvider`, or stored with `trace.ContextWithSpanContext`, are
converted to an OpenTelemetry span context automatically for duration, body
size, and active-request measurements.

## API reference

- [`metrics/otel` on pkg.go.dev](https://pkg.go.dev/go.zerohttp.dev/contrib/metrics/otel/v2)
- [`metrics/otel/otlp` on pkg.go.dev](https://pkg.go.dev/go.zerohttp.dev/contrib/metrics/otel/otlp/v2)
