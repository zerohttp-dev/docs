---
title: Redis
weight: 1
---

The Redis module under `storage/redis` provides an implementation of zerohttp's
`storage.Storage` interface, plus the optional `Claimer`, `Locker`, and
`Inspector` interfaces that middleware use for distributed coordination.

```shell
go get go.zerohttp.dev/contrib/storage/redis/v2
go get github.com/redis/go-redis/v9
```

## Usage

The package is named `storage`, so alias the import to distinguish it from the
zerohttp storage package.

```go
import (
    "time"

    redisstorage "go.zerohttp.dev/contrib/storage/redis/v2"
    "github.com/redis/go-redis/v9"
)

client := redis.NewClient(&redis.Options{Addr: "localhost:6379"})

store := redisstorage.New(client, redisstorage.Config{
    KeyPrefix: "myapp:",
    LockTTL:   30 * time.Second,
})
```

`redisstorage.Config` fields:

| Field | Default | Description |
|---|---|---|
| `KeyPrefix` | empty | Prefix prepended to every key. A separator is inserted when the prefix does not already end with a colon. |
| `LockTTL` | `30s` | Default TTL for distributed locks. Negative values are rejected. |
| `MaxKeyLength` | 512 | Longest Redis key. Longer keys are replaced by a SHA-256 digest. |

`redisstorage.Store` implements:

- `storage.Storage`: `Get`, `Set`, `Delete`, `Close`.
- `storage.Claimer`: `ClaimToken`. Claiming is atomic, so a token is consumed
  at most once. JWT refresh rotation uses it.
- `storage.Locker`: `Lock`, `Unlock`. `Lock` stores a random token with the
  lock and returns it. `Unlock` releases the lock only when the caller presents
  that token, using a Lua compare-and-delete. A stale token, for example after
  the TTL expired and another process acquired the lock, leaves the new lock in
  place and returns `storage.ErrLockNotHeld`.
- `storage.Inspector`: `TTL`.

## When to use it

Use `storage/redis` directly when building a custom middleware backend or when
wrapping it for JWT revocation. The cache, idempotency, and rate-limit modules
ship their own Redis stores because they serialize middleware-specific records
and use Lua scripts for atomic operations.

For JWT authentication, the Redis storage provides the revocation backend and
the claiming needed for atomic refresh-token rotation:

```go
tokenStore, err := jwx.NewTokenStore(jwx.Config{
    KeySet:  keySet,
    Storage: store,
})
```

## Reference

- [API reference](https://pkg.go.dev/go.zerohttp.dev/contrib/storage/redis/v2)
- [zerohttp storage interface]({{< ref "/docs/packages/storage" >}})
- [JWT auth JWX]({{< ref "/docs/contrib/middleware/jwtauth/jwx" >}})

