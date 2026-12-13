---
title: Redis
weight: 1
---

The Redis module under `middleware/ratelimit/redis` provides an implementation
of the zerohttp rate-limit middleware's `Store`. Limits are shared across
server instances.

```shell
go get go.zerohttp.dev/contrib/middleware/ratelimit/redis/v2
go get github.com/redis/go-redis/v9
```

## Usage

The package is named `redis`, so alias the import to distinguish it from the
go-redis package.

```go
import (
    "time"

    "github.com/redis/go-redis/v9"
    redisratelimit "go.zerohttp.dev/contrib/middleware/ratelimit/redis/v2"
    zratelimit "go.zerohttp.dev/zerohttp/v2/middleware/ratelimit"
)

client := redis.NewClient(&redis.Options{Addr: "localhost:6379"})

store := redisratelimit.New(client, redisratelimit.Config{
    KeyPrefix: "ratelimit:",
})

app.Use(zratelimit.New(zratelimit.Config{
    Algorithm:      zratelimit.SlidingWindow,
    Window:         time.Minute,
    Rate:           100,
    Store:          store,
    IncludeHeaders: new(true),
}))
```

`redis.Config` fields:

| Field | Default | Description |
|---|---|---|
| `KeyPrefix` | `zerohttp:ratelimit:` | Prefix for Redis keys. |
| `NoPrefix` | false | Disable the default namespace. |
| `MaxKeyLength` | 512 | Longest Redis key. Longer keys are replaced by a SHA-256 digest. |

The middleware passes its `Limit` with every request, so one store can serve
middleware instances with different rates, windows, and algorithms. Configure
`Rate`, `Window`, and `Algorithm` on the middleware, not on the store.

The Redis store uses Lua scripts so check and record are atomic. Keys expire
when their window or bucket is no longer needed, and the token bucket refresh
keeps the key alive until the bucket can refill fully. Algorithms use the Redis
server clock, so client clock skew does not affect refill or reset times.

Redis errors and unexpected Lua results are returned to the middleware, which
applies its `FailOpen` policy. With the default `FailOpen: false` the request
is denied with 503 Service Unavailable; with `FailOpen: true` it is admitted.

## Reference

- [API reference](https://pkg.go.dev/go.zerohttp.dev/contrib/middleware/ratelimit/redis/v2)
- [zerohttp rate limiting middleware]({{< ref "/docs/middleware/ratelimit" >}})
