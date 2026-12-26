---
title: OpenTelemetry OTLP
weight: 3
---

The `metrics/otel/otlp` module configures an OpenTelemetry `MeterProvider`
with OTLP gRPC or HTTP metric export. It also exposes a cumulative
`ManualReader` for the registry adapter's `Gather` method.

To set up logs, traces, metrics, the HTTP observer, and the registry adapter
together, use the [OpenTelemetry stack]({{< ref "/docs/contrib/observability/otel" >}})
helper.

```shell
go get go.zerohttp.dev/contrib/metrics/otel/otlp/v2
```

## Usage

```go
provider, err := otlpmetrics.NewHTTP(ctx, otlpmetrics.Config{
    ServiceName: "orders",
    Endpoint:    "localhost:4318",
    Insecure:    true,
    Interval:    5 * time.Second,
    Timeout:     10 * time.Second,
})
if err != nil {
    log.Fatal(err)
}
defer provider.Shutdown(shutdownCtx)
```

Pass `provider.MeterProvider` to the observer or registry adapter. Pass
`provider.Reader` to `registry.RegistryConfig.Reader` when `Gather` is needed.
`Provider.Shutdown` flushes and stops the `MeterProvider`; it is idempotent and
returns the first shutdown error on repeated calls. It is safe to call on a
nil provider.

Set `GatherReader: new(false)` when the manual reader is not needed, such as
observer-only setups or configurations that use only `ExtraReaders`. In that
case `Provider.Reader` is nil.

## Exporters

- `NewGRPC` creates a gRPC OTLP metric exporter and periodic reader.
- `NewHTTP` creates an HTTP OTLP metric exporter and periodic reader.

Both constructors validate the configuration, build the resource, create the
exporter, and return a `*Provider`. Invalid configuration, exporter creation
errors, and resource detector errors are returned before the provider is
constructed. `Provider.MeterProvider` is always populated on success.

## Configuration

| Field | Default | Description |
|---|---|---|
| `ServiceName` | required unless `Resource` is set | `service.name` resource attribute |
| `Endpoint` | exporter defaults | OTLP endpoint in `host:port` form |
| `EndpointURL` | exporter defaults | OTLP endpoint as a URL; takes precedence over `Endpoint` |
| `Insecure` | false | Disable TLS; mutually exclusive with `TLSConfig` |
| `TLSConfig` | TLS defaults | Client TLS configuration; mutually exclusive with `Insecure` |
| `Headers` | none | Headers sent with every export request |
| `Compression` | empty | `"gzip"`, `"none"`, or empty for exporter default |
| `Resource` | built from service name | Shared resource; takes precedence over `ServiceName`, `ResourceAttributes`, and `ResourceDetectors` |
| `ResourceDetectors` | none | Additional resource detectors passed to `resource.New` |
| `ResourceAttributes` | none | Additional resource attributes |
| `Interval` | SDK default | Periodic export interval |
| `Timeout` | SDK default | Export timeout |
| `TemporalitySelector` | exporter default | Selects temporality per instrument kind |
| `CardinalityLimit` | SDK default | Cardinality limit; a pointer to 0 disables the limit |
| `GatherReader` | enabled | Attach the cumulative `ManualReader`; a pointer to false disables it |
| `ExtraReaders` | none | Additional SDK metric readers attached to the provider |
| `SetGlobalProvider` | false | Install the provider as `otel.GetMeterProvider()` |

`ExtraReaders` can include the official OpenTelemetry Prometheus exporter when
OpenTelemetry-native metrics, including observer semantic-convention metrics,
must also be exposed in Prometheus format.

## API reference

[`metrics/otel/otlp` on pkg.go.dev](https://pkg.go.dev/go.zerohttp.dev/contrib/metrics/otel/otlp/v2)
