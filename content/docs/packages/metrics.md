---
title: Metrics
weight: 60
---

`metrics` provides Prometheus-compatible counters, gauges, and histograms with no external dependencies. When enabled, zerohttp collects HTTP metrics automatically.

## Enable metrics

```go
app := zh.New(zh.Config{
    Metrics: metrics.Config{
        Enabled: new(true),
    },
})
```

By default the metrics are served on a separate server at `localhost:9090/metrics`. Keeping them off the public listener avoids exposing internal labels to the internet. Set `ServerAddr` to `new("")` to serve them on the main server instead; when a `Registry` is configured, zerohttp automatically excludes the configured `Endpoint` from the collected metrics. Observer-only mode serves no endpoint and does not add that exclusion.

## Built-in HTTP metrics

| Metric | Type | Labels |
|---|---|---|
| `http_requests_total` | Counter | method, status, path |
| `http_request_duration_seconds` | Histogram | method, status, path |
| `http_request_size_bytes` | Histogram | method, path |
| `http_response_size_bytes` | Histogram | method, status, path |
| `http_requests_in_flight` | Gauge | method, path |

The names are exported as `HTTPRequestsTotalName`,
`HTTPRequestDurationName`, `HTTPRequestSizeName`, `HTTPResponseSizeName`, and
`HTTPRequestsInFlightName`. `metrics.BuiltinHTTPMetricNames()` returns all five
as a new slice, for example to pass to an OpenTelemetry registry adapter's
`Ignore` list when the observer records HTTP metrics instead.

Paths are labeled by registered route pattern (`/users/{id}` rather than `/users/42`) when the middleware runs on a zerohttp server, which keeps cardinality low. Implicit HEAD requests use their GET route's pattern. Auto-generated OPTIONS responses and 405 responses resolve to the matched path's route pattern. Requests that match no route, including 404s, use the constant label `unmatched` instead of the raw path.

## Custom metrics

```go
app.GET("/orders", zh.HandlerFunc(func(w http.ResponseWriter, r *http.Request) error {
    reg := metrics.SafeRegistry(metrics.GetRegistry(r.Context()))

    reg.Counter("orders_total", "status").
        WithLabelValues("completed").
        Inc()

    return zh.Render.JSON(w, http.StatusOK, order)
}))
```

`SafeRegistry` returns a no-op registry when metrics are disabled, so handlers do not need nil checks. `app.Metrics()` returns the same no-op registry when metrics are disabled.

The three metric types:

```go
counter := reg.Counter("requests_total", "endpoint", "status")
counter.WithLabelValues("/api/users", "200").Inc()

gauge := reg.Gauge("active_connections", "service")
gauge.WithLabelValues("api").Set(42)

hist := reg.Histogram("request_duration_seconds",
    []float64{0.01, 0.05, 0.1, 0.5, 1, 5},
    "endpoint")
hist.WithLabelValues("/api/users").Observe(0.045)
```

Counters accept positive fractional increments and are stored to the nearest
0.001; negative, NaN, and infinite increments are ignored. Gauges round to the
nearest 0.001 and ignore NaN and infinite values. Histograms ignore negative,
NaN, and infinite observations. Label values may contain any byte, including
NUL.

Registration is idempotent for a matching schema: the first call fixes the
label names, histogram buckets, and HELP text, and later calls with the same
name and schema return the same series. A name used by another metric type or
a different label set panics. Use the strict constructors to get an error
instead:

```go
counter, err := reg.RegisterCounter("orders_total", "Orders processed.", "status")
if err != nil {
    // errors.Is(err, metrics.ErrMetricTypeConflict), ErrDuplicateMetric,
    // ErrLabelMismatch, or ErrBucketMismatch
    return err
}
```

`MetricFamily` returned by `Gather` carries the registered HELP text and label
names alongside the type and metrics.

## Configuration

| Field | Default | Description |
|---|---|---|
| `Enabled` | `nil` (disabled) | Turn collection on |
| `Observer` | `nil` | External request observer, such as the OpenTelemetry observer; when set with `Registry` nil, metrics are observer-only |
| `Endpoint` | `/metrics` | Metrics path |
| `ServerAddr` | `localhost:9090` | Dedicated metrics listener; `new("")` uses the main server |
| `DurationBuckets` | 5ms to 10s | Request duration histogram buckets |
| `SizeBuckets` | 100B to 10MB | Request and response size buckets |
| `ExcludedPaths` | none | Paths to skip |
| `IncludedPaths` | none | Paths to include exclusively |
| `PathLabelFunc` | identity | Transform the path label |
| `RoutePattern` | nil | Resolve requests to route patterns |
| `CustomLabels` | nil | Add per-request labels |

`ExcludedPaths` and `IncludedPaths` support exact matches, prefixes ending in `/`, and wildcards ending in `*`. Setting both panics.

## Registry control

`metrics.NewRegistry` creates a standalone registry. `metrics.RegistryConfig.MaxCardinality` limits unique label combinations per metric; the default is 1000. When the limit is reached, new combinations are dropped and their handles are no-ops. Existing series are never evicted, so handles already returned by `WithLabelValues` stay valid. Set `MaxCardinality` to 0 for unlimited (not recommended with user-controlled labels). `metrics.Handler(reg)` exposes any registry as an `http.Handler` using the Prometheus text exposition format version 0.0.4.

## Context-aware recording

The `Registry` interfaces keep their v2 signatures. Implementations can
additionally implement the optional `ContextCounter`, `ContextGauge`, and
`ContextHistogram` handle interfaces to receive the request context, for
example to attach OpenTelemetry exemplars. Recording helpers call the context
method when it exists and fall back to the plain method otherwise:

```go
counter := reg.Counter("orders_total", "status")
metrics.CounterInc(r.Context(), counter.WithLabelValues("completed"))

gauge := reg.Gauge("in_flight")
metrics.GaugeSet(r.Context(), gauge, 12)

hist := reg.Histogram("order_duration_seconds", nil)
metrics.HistogramObserve(r.Context(), hist, elapsed.Seconds())
```

The helpers are `CounterInc`, `CounterAdd`, `GaugeInc`, `GaugeDec`,
`GaugeSet`, `GaugeAdd`, `GaugeSub`, and `HistogramObserve`. Calling the plain
handle methods still works and compiles, without context-derived exemplars.

When a block records many series, bind the context once:

```go
bound := metrics.BindContext(r.Context(), reg)
bound.Counter("cache_requests_total", "result").WithLabelValues("hit").Inc()
bound.Histogram("cache_lookup_seconds", nil).Observe(elapsed.Seconds())
```

`BindContext` returns a small view over any registry. A nil context is treated
as `context.Background()`, a nil registry returns the no-op registry, bound
handles preserve their context through `WithLabelValues`, and binding an
already bound registry rebinds it to the new context.

To expose a registry to handlers without setting `metrics.Config.Registry`,
install `RegistryMiddleware`:

```go
app.Use(metrics.RegistryMiddleware(reg))
```

It stores `reg` in every request context so `GetRegistry` and `BindContext`
see it. A nil or typed-nil registry returns a pass-through middleware. This is
useful in observer-only mode: the observer records HTTP metrics while handlers
and middleware record custom metrics through the registry in the request
context. When metrics are enabled and `metrics.Config.Registry` is set, the
built-in metrics middleware already stores that registry in each request
context.

Registries that need the scrape context or can report collection errors can
implement `ContextGatherer`:

```go
type ContextGatherer interface {
    GatherContext(ctx context.Context) ([]MetricFamily, error)
}
```

`metrics.Handler` uses `GatherContext(r.Context())` when available and
responds with HTTP 500 if collection fails. `BindContext` forwards
`GatherContext` to the underlying registry.

## Observers

For backends other than `Registry`, set `Config.Observer`. The observer
receives a `RequestObservation` after every request, including handlers that
panic and panics handled by the recover middleware:

```go
type RequestObserver interface {
    ObserveRequest(ctx context.Context, obs RequestObservation)
}
```

`RequestObservation` carries the request, matched route pattern (empty when
unmatched), final status code, start time, duration, request and response
sizes, panic status and original panic value, and custom label values. Do not
retain the observation or export the raw panic value by default; it may contain
sensitive data.

An observer that tracks requests in flight can also implement
`RequestLifecycleObserver`:

```go
type RequestLifecycleObserver interface {
    StartRequest(ctx context.Context, req *http.Request) RequestSession
}

type RequestSession interface {
    End(ctx context.Context, obs RequestObservation)
}
```

A non-nil session replaces `ObserveRequest` for that request. Panics from the
observer or session callbacks are recovered and logged so they cannot replace
a handler panic or abort a response.

When `Enabled` is true and `Registry` is nil while `Observer` is set, the server
runs in observer-only mode: no default registry or metrics server is created,
and the built-in registry metrics are disabled. Pass an explicit `Registry` to
feed both. When constructing the middleware directly, `NewMiddleware` ignores
`Enabled` and is active when `Registry` or `Observer` is non-nil.

## API reference

[`metrics` on pkg.go.dev](https://pkg.go.dev/go.zerohttp.dev/zerohttp/v2/metrics)
