---
title: Autocert
weight: 1
---

The autocert extension wraps `golang.org/x/crypto/acme/autocert` to provide
Let's Encrypt certificates for zerohttp. The wrapper adds the hostname list
that zerohttp needs when it starts HTTP/3 and WebTransport alongside HTTPS.

```shell
go get go.zerohttp.dev/contrib/extensions/autocert/v2
go get golang.org/x/crypto/acme/autocert
```

## Usage

```go
import (
    "context"
    "log"
    "net/http"

    zcautocert "go.zerohttp.dev/contrib/extensions/autocert/v2"
    zh "go.zerohttp.dev/zerohttp/v2"
    "golang.org/x/crypto/acme/autocert"
)

hosts := []string{"example.com", "www.example.com"}
mgr := zcautocert.New(
    autocert.DirCache("/var/cache/certs"),
    hosts,
)

app := zh.New(zh.Config{
    HTTP: zh.HTTPConfig{Addr: ":80"},
    TLS:  zh.TLSConfig{Addr: ":443"},
    Extensions: zh.ExtensionsConfig{
        AutocertManager: mgr,
    },
})

log.Fatal(app.Start(context.Background()))
```

`Start` serves ACME HTTP-01 challenges on the plain HTTP address, redirects
other traffic to HTTPS, and provisions certificates on demand.

`New` accepts any `autocert.Cache`, so use `autocert.DirCache` with a
persistent, restricted directory in production. It panics when the cache is nil
or the hostname list is empty, and rejects an empty hostname. The wrapper
exposes `GetCertificate`, `HTTPHandler`, and `Hostnames`.

To request an RSA certificate in addition to the ECDSA one for older clients,
set `Extensions.AutocertRSALegacyFallback`.

## Reference

- [Example](https://github.com/zerohttp-dev/contrib/tree/master/examples/extensions/autocert)
- [API reference](https://pkg.go.dev/go.zerohttp.dev/contrib/extensions/autocert/v2)
- [zerohttp autocert interface]({{< ref "/docs/packages/extensions/autocert" >}})
