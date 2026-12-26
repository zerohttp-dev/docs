---
title: Logging
weight: 5
---

OpenTelemetry logging integration for zerohttp:

- `log/otel/otlp` returns an `slog.Handler` backed by an OTLP gRPC or HTTP log exporter with minimum level filtering and trace context bridging.

For JSON trace correlation without OTLP export, use `log.NewTraceHandler` from the core `log` package.
