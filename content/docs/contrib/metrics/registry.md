---
title: OpenTelemetry Registry
weight: 2
---

The `metrics/otel/registry` module implements zerohttp's `metrics.Registry`
over an OpenTelemetry meter. It feeds core middleware metrics, custom metrics,
and `/metrics` into the same OTLP pipeline as the observer.

For one-call setup of this adapter with the observer, OTLP metrics, traces,
and logs, see the [OpenTelemetry stack]({{< ref "/docs/contrib/observability/otel" >}}).

```shell
go get go.zerohttp.dev/contrib/metrics/otel/registry/v2
go get go.zerohttp.dev/contrib/metrics/otel/otlp/v2
```

## Usage

Pass a cumulative reader, usually `Provider.Reader` from
`contrib/metrics/otel/otlp`:

```go
provider, err := otlpmetrics.NewGRPC(ctx, otlpmetrics.Config{
    ServiceName: "orders",
    Endpoint:    "localhost:4317",
    Insecure:    true,
})
if err != nil {
    log.Fatal(err)
}

reg, err := otelregistry.NewRegistry(otelregistry.RegistryConfig{
    MeterProvider: provider.MeterProvider,
    Reader:        provider.Reader,
    Ignore:        zhmetrics.BuiltinHTTPMetricNames(),
})
if err != nil {
    log.Fatal(err)
}
```

Pass `reg` in `metrics.Config.Registry`. `Ignore` skips names whose handles
become no-ops and whose families are not gathered, which avoids exporting both
semantic-convention and zerohttp naming for built-in HTTP metrics when the
observer is also enabled. `zhmetrics.BuiltinHTTPMetricNames()` returns the five
built-in HTTP metric names for this purpose; individual names are also exported
as `HTTPRequestsTotalName`, `HTTPRequestDurationName`,
`HTTPRequestSizeName`, `HTTPResponseSizeName`, and `HTTPRequestsInFlightName`.

## Recording and names

Adapter handles implement `metrics.ContextCounter`, `metrics.ContextGauge`,
and `metrics.ContextHistogram`, so the core recording helpers and
`metrics.BindContext` pass the request context to the instruments for
exemplars. Value filtering matches the core registry: non-positive, NaN, and
infinite counter values, negative, NaN, and infinite histogram observations,
and NaN or infinite gauge values are ignored.

With the default name mapping, valid zerohttp names stay unchanged. Invalid
characters are replaced with `_`, a name not starting with a letter gains an
`x_` prefix, units are inferred from `_seconds` (`s`) and `_bytes` (`By`), and
`_total` is not stripped. `MapName` overrides the OpenTelemetry name and unit;
set it when exporting through OpenTelemetry's Prometheus exporter if a counter
such as `orders_total` could collide with a gauge named `orders`, since OTel
instrument names are lowercased. `Gather` returns the original zerohttp name,
HELP text, label names, and values.

Use a distinct `InstrumentationName` for each registry sharing a
`MeterProvider`; `Gather` filters collected metrics by scope and instrument
name. Registration conflicts panic in `Counter`, `Gauge`, and `Histogram`, and
return core errors such as `ErrMetricTypeConflict`, `ErrLabelMismatch`, and
`ErrBucketMismatch` from the strict `Register*` methods.

`MaxCardinality` limits unique label combinations per metric, defaulting to
1000. Set it to a pointer to 0 for unlimited series.

## Gather and collectors

`GatherContext(ctx)` runs registered collectors, collects from `Reader`, and
converts counters, gauges, and explicit-bucket histograms to
`metrics.MetricFamily`. Seen-but-unrecorded series are synthesized as zeros,
matching core behavior. A delta reader that reports delta temporality for sums
or histograms returns `ErrNonCumulativeReader`; gauges carry no temporality and
are not rejected. An aggregation that cannot be represented as a core metric
type returns `ErrUnsupportedAggregation`. A recorded metric whose view drops
all data also returns `ErrUnsupportedAggregation`, while a dropped metric with
only unrecorded zero-synthesized series is not detected as dropped. `Gather()`
calls `GatherContext(context.Background())` and returns the families collected
so far on error.

`metrics.Handler` uses `GatherContext` and responds with HTTP 500 when
collection fails. The OTel registry covers adapter-registered metrics; attach
the official OpenTelemetry Prometheus exporter through
`otlpmetrics.Config.ExtraReaders` to expose OpenTelemetry-native metrics and
exemplars in Prometheus format.

## API reference

[`metrics/otel/registry` on pkg.go.dev](https://pkg.go.dev/go.zerohttp.dev/contrib/metrics/otel/registry/v2)
