---
title: JWX
weight: 1
---

The jwx module under `middleware/jwtauth/jwx` implements the zerohttp JWT
middleware's `Store` with
[lestrrat-go/jwx](https://github.com/lestrrat-go/jwx), including validation,
signing, revocation, and atomic refresh-token consumption. Use it with a
`storage.Storage` backend that also implements `storage.Claimer` for
revocation.

```shell
go get go.zerohttp.dev/contrib/middleware/jwtauth/jwx/v2
go get go.zerohttp.dev/contrib/storage/redis/v2
go get github.com/lestrrat-go/jwx/v3
go get github.com/redis/go-redis/v9
```

## Usage

The package is named `jwx`, so alias the import to distinguish it from the
core middleware package.

```go
import (
    "log"
    "os"

    "github.com/lestrrat-go/jwx/v3/jwa"
    "github.com/lestrrat-go/jwx/v3/jwk"
    "github.com/redis/go-redis/v9"
    jwxjwtauth "go.zerohttp.dev/contrib/middleware/jwtauth/jwx/v2"
    redisstorage "go.zerohttp.dev/contrib/storage/redis/v2"
    zjwtauth "go.zerohttp.dev/zerohttp/v2/middleware/jwtauth"
)

secret := []byte(os.Getenv("JWT_SECRET"))
if len(secret) < 32 {
    log.Fatal("JWT_SECRET must be at least 32 bytes")
}
key, err := jwk.Import(secret)
if err != nil {
    log.Fatal(err)
}
keySet := jwk.NewSet()
if err := keySet.AddKey(key); err != nil {
    log.Fatal(err)
}

client := redis.NewClient(&redis.Options{Addr: "localhost:6379"})
storage := redisstorage.New(client, redisstorage.Config{
    KeyPrefix: "myapp:",
})

tokenStore, err := jwxjwtauth.NewTokenStore(jwxjwtauth.Config{
    KeySet:    keySet,
    Algorithm: jwa.HS256(),
    Storage:   storage,
})
if err != nil {
    log.Fatal(err)
}

app.Use(zjwtauth.New(zjwtauth.Config{
    Store:          tokenStore,
    RequiredClaims: []string{"sub"},
}))
```

`Storage` must implement `storage.Claimer`. `NewTokenStore` returns
`jwtauth.ErrAtomicConsumeNotSupported` when it does not, so refresh-token
rotation is always single-use.

The example loads `JWT_SECRET` from the environment. Keep the real key in a
secret manager or your deployment configuration, and never commit it.

`jwxjwtauth.Config` fields:

| Field | Description |
|---|---|
| `KeySet` | JWK set used for validation and signing. Required unless `KeySetFunc` is set. |
| `KeySetFunc` | Returns a refreshed JWK set for each operation, for example from a `jwk.Cache` backed by a JWKS endpoint. Takes precedence over `KeySet`. |
| `Storage` | Revocation backend. Required. |
| `Algorithm` | Signing algorithm. Defaults to `jwa.HS256()`. |
| `Issuer`, `Audience` | Expected claims, enforced when set. Use `DisableIssuerValidation` or `DisableAudienceValidation` to opt out. |
| `RequiredClaims` | Claims that must be present. Validation fails when any are missing. |
| `RevocationTTL` | Fallback lifetime for a revocation marker when claims have no `exp`. Defaults to 7 days. |
| `TokenKeyFunc` | Builds the revocation key from claims. Defaults to `sub:jti`, then `sub:sid`, then `sub:exp`. |
| `KeySelector` | Chooses the signing or validation key. Defaults to matching `kid`, then the first suitable key. During `Generate` it receives the normalized claims and an empty `kid`; during `Validate` the claims are not authenticated yet, so select a per-tenant key set or rely on `kid`. |
| `ClockSkew` | Tolerates clock differences for `exp`, `nbf`, and `iat`. |

Validation requires an `exp` claim by default and rejects tokens without one.
Set `DisableExpirationValidation` only when integrating with a provider whose
tokens use a different expiry scheme. Generation also refuses to sign claims
that would produce a token without `exp`: it uses the ttl when positive, then
preserves an `exp` already present in the claims. Claims may be a
`map[string]any`, the core `jwtauth.HS256Claims` type, or any other custom
string-keyed map.

Revocation markers use the token's remaining lifetime. Claims without `exp` use
`RevocationTTL`, and already-expired tokens are not stored, so a marker never
lives forever. Revoking a token with a `sid` claim also revokes the session;
`Consume` still claims only the token identified by the claims.

A static `jwk.Fetch` result is a snapshot and does not pick up rotated or
expired keys. For a JWKS endpoint, use `KeySetFunc` with `jwk.Cache` and an
HTTP client that has a timeout.

Token extraction, cookies, handlers, and path filters are configured on the
core middleware's `Config`, not on this store. See the zerohttp JWT page for
those options.

## Reference

- [Example](https://github.com/zerohttp-dev/contrib/tree/master/examples/middleware/jwtauth)
- [API reference](https://pkg.go.dev/go.zerohttp.dev/contrib/middleware/jwtauth/jwx/v2)
- [zerohttp JWT middleware]({{< ref "/docs/middleware/jwtauth" >}})
- [Redis storage adapter]({{< ref "/docs/contrib/storage/redis" >}})
