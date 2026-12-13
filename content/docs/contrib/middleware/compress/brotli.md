---
title: Brotli
weight: 1
---

The Brotli module under `middleware/compress/brotli` provides a provider for
the zerohttp compression middleware. Brotli typically provides 20-26% better
compression than gzip.

```shell
go get go.zerohttp.dev/contrib/middleware/compress/brotli/v2
```

## Usage

The package is named `brotli`.

```go
import (
    "go.zerohttp.dev/contrib/middleware/compress/brotli/v2"
    zcompress "go.zerohttp.dev/zerohttp/v2/middleware/compress"
)

app.Use(zcompress.New(zcompress.Config{
    Level: 6,
    Algorithms: []zcompress.Algorithm{
        "br",
        zcompress.Gzip,
    },
    Providers: []zcompress.Provider{
        brotli.Provider{},
    },
}))
```

`Provider` has no fields. The middleware's `Config.Level` controls the codec.
Brotli accepts levels 0 (fastest) through 11 (best compression), and `New`
panics when the configured level is outside that range. The default middleware
level is 6.

Algorithms are tried in order based on the client's `Accept-Encoding` header,
so list the preferred encoding first. The core compression page covers MIME
types, path filters, and the rest of the middleware config.

## Reference

- [API reference](https://pkg.go.dev/go.zerohttp.dev/contrib/middleware/compress/brotli/v2)
- [zerohttp compression middleware]({{< ref "/docs/middleware/compress" >}})
