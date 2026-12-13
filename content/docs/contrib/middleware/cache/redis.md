---
title: Redis
weight: 1
---

The Redis module under `middleware/cache/redis` provides an implementation of
the zerohttp cache middleware's `Store`. Cached responses are shared across
server instances.

```shell
go get go.zerohttp.dev/contrib/middleware/cache/redis/v2
go get github.com/redis/go-redis/v9
```

## Usage

The package is named `redis`, so alias the import to distinguish it from the
go-redis package.

```go
import (
    "context"
    "time"

    "github.com/redis/go-redis/v9"
    rediscache "go.zerohttp.dev/contrib/middleware/cache/redis/v2"
    zcache "go.zerohttp.dev/zerohttp/v2/middleware/cache"
)

client := redis.NewClient(&redis.Options{Addr: "localhost:6379"})

store := rediscache.New(client, rediscache.Config{
    KeyPrefix: "zerohttp:cache",
})

app.Use(zcache.New(zcache.Config{
    DefaultTTL: time.Minute,
    Store:      store,
}))
```

`redis.Config` fields:

| Field | Default | Description |
|---|---|---|
| `KeyPrefix` | `zerohttp:cache:` | Prefix for Redis keys. A separator is inserted when the prefix does not already end with a colon. |
| `NoPrefix` | false | Disable the default namespace. |
| `MaxKeyLength` | 512 | Longest Redis key. Longer keys are replaced by a SHA-256 digest. |

The client may be `*redis.Client`, `*redis.ClusterClient`,
`redis.UniversalClient`, or any type implementing the module's `Client`
interface. The caller owns and closes the client. Middleware behavior,
invalidation, and `cache.Record` are documented on the core cache page.

## Reference

- [API reference](https://pkg.go.dev/go.zerohttp.dev/contrib/middleware/cache/redis/v2)
- [zerohttp cache middleware]({{< ref "/docs/middleware/cache" >}})
