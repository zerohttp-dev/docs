---
title: Examples
weight: 7
---

Every contrib module has a runnable example in the consolidated
[`examples`](https://github.com/zerohttp-dev/contrib/tree/v2/examples) module.
Run one from that directory:

```shell
cd examples
go run ./middleware/cache
```

## Extensions

| Example | Description |
|---|---|
| [`extensions/autocert`](https://github.com/zerohttp-dev/contrib/tree/v2/examples/extensions/autocert) | Let's Encrypt certificates with automatic renewal |
| [`extensions/http3`](https://github.com/zerohttp-dev/contrib/tree/v2/examples/extensions/http3) | HTTP/3 over QUIC with TLS |
| [`extensions/http3_autocert`](https://github.com/zerohttp-dev/contrib/tree/v2/examples/extensions/http3_autocert) | HTTP/3 with automatic certificates |
| [`extensions/websocket`](https://github.com/zerohttp-dev/contrib/tree/v2/examples/extensions/websocket) | WebSocket echo server with a browser UI |
| [`extensions/webtransport`](https://github.com/zerohttp-dev/contrib/tree/v2/examples/extensions/webtransport) | WebTransport streams and datagrams |
| [`extensions/webtransport_autocert`](https://github.com/zerohttp-dev/contrib/tree/v2/examples/extensions/webtransport_autocert) | WebTransport with automatic certificates |

## Middleware backends

| Example | Description |
|---|---|
| [`middleware/cache`](https://github.com/zerohttp-dev/contrib/tree/v2/examples/middleware/cache) | Redis response cache with ETags and `Vary` |
| [`middleware/compress`](https://github.com/zerohttp-dev/contrib/tree/v2/examples/middleware/compress) | Brotli, Zstd, Gzip, and Deflate compression |
| [`middleware/idempotency`](https://github.com/zerohttp-dev/contrib/tree/v2/examples/middleware/idempotency) | Redis-backed idempotent payments |
| [`middleware/jwtauth`](https://github.com/zerohttp-dev/contrib/tree/v2/examples/middleware/jwtauth) | JWX tokens, refresh rotation, and Redis revocation |
| [`middleware/ratelimit`](https://github.com/zerohttp-dev/contrib/tree/v2/examples/middleware/ratelimit) | Distributed sliding-window rate limits |
| [`middleware/tracer`](https://github.com/zerohttp-dev/contrib/tree/v2/examples/middleware/tracer) | OpenTelemetry traces exported over OTLP |

## SSE and storage

| Example | Description |
|---|---|
| [`sse/redis`](https://github.com/zerohttp-dev/contrib/tree/v2/examples/sse/redis) | Redis Streams replay and Pub/Sub fan-out |
| [`storage/redis`](https://github.com/zerohttp-dev/contrib/tree/v2/examples/storage/redis) | Redis storage wired into the idempotency middleware |
