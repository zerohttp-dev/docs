---
title: Redis
weight: 1
---

The Redis module under `middleware/idempotency/redis` provides an
implementation of the zerohttp idempotency middleware's store and distributed
locker.

```shell
go get go.zerohttp.dev/contrib/middleware/idempotency/redis/v2
go get github.com/redis/go-redis/v9
```

## Usage

The package is named `redis`, so alias the import to distinguish it from the
go-redis package.

```go
import (
    "time"

    "github.com/redis/go-redis/v9"
    redisidempotency "go.zerohttp.dev/contrib/middleware/idempotency/redis/v2"
    zidempotency "go.zerohttp.dev/zerohttp/v2/middleware/idempotency"
)

client := redis.NewClient(&redis.Options{Addr: "localhost:6379"})

store := redisidempotency.New(client, redisidempotency.Config{
    KeyPrefix: "idempotency",
    LockTTL:   30 * time.Second,
})

app.Use(zidempotency.New(zidempotency.Config{
    Store: store,
}))
```

`redis.Config` fields:

| Field | Default | Description |
|---|---|---|
| `KeyPrefix` | `zerohttp:idempotency:` | Prefix for records and locks. |
| `NoPrefix` | false | Disable the default namespace. |
| `LockTTL` | `30s` | TTL for in-flight request locks. Negative values are rejected. |
| `MaxKeyLength` | 512 | Longest Redis key. Longer keys are replaced by a SHA-256 digest. |

The store implements `idempotency.Store`, including its lease-based `Lock` and
`Unlock` methods, so concurrent requests with the same idempotency key wait for
the in-flight request instead of processing twice. Locks store a random token
and release with a Lua compare-and-delete: a caller whose lease expired cannot
release a lock that another request has since acquired, and receives
`storage.ErrLockNotHeld`. See the core idempotency page for key requirements,
TTLs, and response handling.

## Reference

- [API reference](https://pkg.go.dev/go.zerohttp.dev/contrib/middleware/idempotency/redis/v2)
- [zerohttp idempotency middleware]({{< ref "/docs/middleware/idempotency" >}})
