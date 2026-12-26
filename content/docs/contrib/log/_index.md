---
title: Logging
weight: 5
---

OpenTelemetry logging integration for zerohttp:

- `log/otel/otlp` returns an `slog.Handler` backed by an OTLP gRPC or HTTP log exporter with minimum level filtering and trace context bridging.
- [`observability/otel`]({{< ref "/docs/contrib/observability/otel" >}}) combines the OTLP log handler with traces, metrics, and trace-correlated JSON logs from one configuration block.

For JSON trace correlation without OTLP export, use `log.NewTraceHandler` from the core `log` package.
