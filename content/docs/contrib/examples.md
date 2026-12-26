---
title: Examples
weight: 7
---

Every contrib module has a runnable example in the consolidated
[`examples`](https://github.com/zerohttp-dev/contrib/tree/master/examples) module.
Run one from that directory:

```shell
cd examples
go run ./middleware/cache
```

## Extensions

| Example | Description |
|---|---|
| [`extensions/autocert`](https://github.com/zerohttp-dev/contrib/tree/master/examples/extensions/autocert) | Let's Encrypt certificates with automatic renewal |
| [`extensions/http3`](https://github.com/zerohttp-dev/contrib/tree/master/examples/extensions/http3) | HTTP/3 over QUIC with TLS |
| [`extensions/http3_autocert`](https://github.com/zerohttp-dev/contrib/tree/master/examples/extensions/http3_autocert) | HTTP/3 with automatic certificates |
| [`extensions/websocket`](https://github.com/zerohttp-dev/contrib/tree/master/examples/extensions/websocket) | WebSocket echo server with a browser UI |
| [`extensions/webtransport`](https://github.com/zerohttp-dev/contrib/tree/master/examples/extensions/webtransport) | WebTransport streams and datagrams |
| [`extensions/webtransport_autocert`](https://github.com/zerohttp-dev/contrib/tree/master/examples/extensions/webtransport_autocert) | WebTransport with automatic certificates |

## Middleware backends

| Example | Description |
|---|---|
| [`middleware/cache`](https://github.com/zerohttp-dev/contrib/tree/master/examples/middleware/cache) | Redis response cache with ETags and `Vary` |
| [`middleware/compress`](https://github.com/zerohttp-dev/contrib/tree/master/examples/middleware/compress) | Brotli, Zstd, Gzip, and Deflate compression |
| [`middleware/idempotency`](https://github.com/zerohttp-dev/contrib/tree/master/examples/middleware/idempotency) | Redis-backed idempotent payments |
| [`middleware/jwtauth`](https://github.com/zerohttp-dev/contrib/tree/master/examples/middleware/jwtauth) | JWX tokens, refresh rotation, and Redis revocation |
| [`middleware/ratelimit`](https://github.com/zerohttp-dev/contrib/tree/master/examples/middleware/ratelimit) | Distributed sliding-window rate limits |
| [`middleware/tracer`](https://github.com/zerohttp-dev/contrib/tree/master/examples/middleware/tracer) | OpenTelemetry traces exported over OTLP |

## Observability

| Example | Description |
|---|---|
| [`observability/prometheus`](https://github.com/zerohttp-dev/contrib/tree/master/examples/observability/prometheus) | Core Prometheus-compatible metrics and `/metrics` |
| [`observability/otel`](https://github.com/zerohttp-dev/contrib/tree/master/examples/observability/otel) | OpenTelemetry observer, traces, and logs over OTLP, observer-only mode |
| [`observability/both`](https://github.com/zerohttp-dev/contrib/tree/master/examples/observability/both) | Prometheus `/metrics` through the OTel registry adapter plus OTLP traces and logs |

Applications that want all three signals from one configuration block can use
the [`observability/otel`]({{< ref "/docs/contrib/observability/otel" >}})
stack helper, as the [starter](https://github.com/zerohttp-dev/starter) does.

## SSE and storage

| Example | Description |
|---|---|
| [`sse/redis`](https://github.com/zerohttp-dev/contrib/tree/master/examples/sse/redis) | Redis Streams replay and Pub/Sub fan-out |
| [`storage/redis`](https://github.com/zerohttp-dev/contrib/tree/master/examples/storage/redis) | Redis storage wired into the idempotency middleware |
