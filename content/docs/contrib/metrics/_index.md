---
title: Metrics
weight: 4
---

OpenTelemetry metrics integrations for zerohttp:

- `metrics/otel` records HTTP server RED metrics using OpenTelemetry HTTP semantic conventions and provides a standalone middleware.
- `metrics/otel/registry` implements zerohttp's `metrics.Registry` over an OpenTelemetry meter with context, exemplars, collectors, and `Gather`.
- [`metrics/otel/otlp`](otlp) configures a `MeterProvider` with OTLP gRPC or HTTP export and a cumulative `ManualReader` for `Gather`.
- [`observability/otel`]({{< ref "/docs/contrib/observability/otel" >}}) configures logs, traces, the HTTP observer, and the registry adapter together from one configuration block.
