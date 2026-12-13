---
title: Zstd
weight: 2
---

The Zstd module under `middleware/compress/zstd` provides a provider for the
zerohttp compression middleware. Zstd provides excellent compression ratios
with very fast decompression.

```shell
go get go.zerohttp.dev/contrib/middleware/compress/zstd/v2
```

## Usage

The package is named `zstd`.

```go
import (
    "go.zerohttp.dev/contrib/middleware/compress/zstd/v2"
    zcompress "go.zerohttp.dev/zerohttp/v2/middleware/compress"
)

app.Use(zcompress.New(zcompress.Config{
    Level: 6,
    Algorithms: []zcompress.Algorithm{
        "zstd",
        zcompress.Gzip,
    },
    Providers: []zcompress.Provider{
        zstd.Provider{},
    },
}))
```

`Provider` has no fields. The middleware's `Config.Level` controls the codec.
Zstd accepts levels 1 (fastest) through 22 (best compression), and `New` panics
when the configured level is outside that range. The default middleware level
is 6.

Algorithms are tried in order based on the client's `Accept-Encoding` header,
so list the preferred encoding first. The core compression page covers MIME
types, path filters, and the rest of the middleware config.

## Reference

- [API reference](https://pkg.go.dev/go.zerohttp.dev/contrib/middleware/compress/zstd/v2)
- [zerohttp compression middleware]({{< ref "/docs/middleware/compress" >}})
