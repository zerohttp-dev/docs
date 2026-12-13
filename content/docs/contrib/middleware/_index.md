---
title: Middleware backends
weight: 4
---

These modules provide the distributed stores used by zerohttp middleware.
Install the core middleware for the behavior and one of these modules for the
shared state. Backend modules live under the interface they implement, so
additional backends can share the same parent path.

| Module | Core middleware | Purpose |
|---|---|---|
| [`cache/redis`](cache/redis) | [Cache]({{< ref "/docs/middleware/cache" >}}) | Shared response cache |
| [`compress/brotli`](compress/brotli) | [Compression]({{< ref "/docs/middleware/compress" >}}) | Brotli codec |
| [`compress/zstd`](compress/zstd) | [Compression]({{< ref "/docs/middleware/compress" >}}) | Zstd codec |
| [`idempotency/redis`](idempotency/redis) | [Idempotency]({{< ref "/docs/middleware/idempotency" >}}) | Distributed idempotency records and locks |
| [`jwtauth/jwx`](jwtauth/jwx) | [JWT Auth]({{< ref "/docs/middleware/jwtauth" >}}) | JWT validation, signing, and revocation |
| [`ratelimit/redis`](ratelimit/redis) | [Rate limiting]({{< ref "/docs/middleware/ratelimit" >}}) | Shared rate-limit counters |
| [`tracer/otel`](tracer/otel) | [Tracer]({{< ref "/docs/middleware/tracer" >}}) | OpenTelemetry tracer implementation |

Each store implements the interface from the corresponding zerohttp middleware,
so behavior and path filters stay in the core middleware's `Config`.
