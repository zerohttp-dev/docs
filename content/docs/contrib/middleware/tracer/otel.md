---
title: OpenTelemetry
weight: 1
---

The OpenTelemetry module under `middleware/tracer/otel` implements zerohttp's
tracer interface. The `otlp` submodule builds a tracer with OTLP export over
HTTP or gRPC.

```shell
go get go.zerohttp.dev/contrib/middleware/tracer/otel/v2
go get go.zerohttp.dev/contrib/middleware/tracer/otel/otlp/v2
```

## Usage

The package is named `tracer`, so alias the import to distinguish it from the
core middleware package.

```go
import (
    "context"
    "time"

    otlpsetup "go.zerohttp.dev/contrib/middleware/tracer/otel/otlp/v2"
    zh "go.zerohttp.dev/zerohttp/v2"
    ztracer "go.zerohttp.dev/zerohttp/v2/middleware/tracer"
)

ctx := context.Background()

tracerImpl, shutdown, err := otlpsetup.NewHTTP(ctx, otlpsetup.Config{
    ServiceName: "zerohttp-example",
    Endpoint:    "localhost:4318",
    Insecure:    true,
})
if err != nil {
    log.Fatal(err)
}
defer func() {
    shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
    defer cancel()
    _ = shutdown(shutdownCtx)
}()

app := zh.New(zh.Config{Tracer: ztracer.Config{TracerField: tracerImpl}})
```

`otlpsetup.Config` fields include:

| Field | Description |
|---|---|
| `ServiceName` | The `service.name` resource attribute. Required unless `Resource` is set. |
| `Endpoint` | OTLP endpoint in `host:port` form. |
| `EndpointURL` | OTLP endpoint as a URL. Takes precedence over `Endpoint`. |
| `Insecure` | Disable TLS. Cannot be combined with `TLSConfig`. |
| `TLSConfig` | Client TLS configuration. Cannot be combined with `Insecure`. |
| `Headers` | Headers sent with every export request. |
| `Sampler` | Sampling strategy. The SDK default samples every root span. |
| `BatchTimeout`, `MaxQueueSize`, `MaxExportBatchSize` | Batch exporter limits. Zero uses the SDK defaults. |
| `SetGlobalProvider` | Install the provider as `otel.GetTracerProvider()`. Defaults to false. |

`otlpsetup.NewHTTP` and `otlpsetup.NewGRPC` return the tracer, a shutdown
function, and an error. The shutdown function flushes and stops the provider;
call it with a bounded context during application shutdown. Use
`oteltracer.New(otelTrace.Tracer)` to wrap a tracer you configured yourself.

Setting `TracerField` in `zh.Config.Tracer` makes `zh.New` install the tracing
middleware automatically. Do not also call `app.Use(ztracer.New(...))`, or each
request produces duplicate spans. Span naming and path filters are configured
on the core middleware's `Config`.

The adapter's `Span` implements `trace.SpanContextProvider`, so
`trace.SpanContextFromContext` reports the active OpenTelemetry span to log
handlers and metric observers. `oteltracer.TraceContextFromContext` converts
the active OpenTelemetry span context into a zerohttp `trace.TraceContext` for
`log.WithTraceContextExtractor`.

See [OpenTelemetry metrics]({{< ref "/docs/contrib/metrics/otel" >}}) and
[OpenTelemetry logs]({{< ref "/docs/contrib/log/otel" >}}) for the companion
signals, or use the
[OpenTelemetry stack]({{< ref "/docs/contrib/observability/otel" >}}) helper
to configure all three signals, the HTTP observer, and the metrics registry
adapter from one configuration block.

## Reference

- [Example](https://github.com/zerohttp-dev/contrib/tree/master/examples/middleware/tracer)
- [API reference](https://pkg.go.dev/go.zerohttp.dev/contrib/middleware/tracer/otel/v2)
- [zerohttp tracer middleware]({{< ref "/docs/middleware/tracer" >}})
- [OpenTelemetry Go](https://opentelemetry.io/docs/languages/go/)
