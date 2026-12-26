---
title: HTTP/3
weight: 2
---

The HTTP/3 extension wraps `quic-go/http3` and implements zerohttp's HTTP/3
server interfaces. zerohttp starts it next to the HTTPS listener and applies
the shared TLS settings.

```shell
go get go.zerohttp.dev/contrib/extensions/http3/v2
go get github.com/quic-go/quic-go
```

## Usage

Create the HTTP/3 server before the app so it can be injected through
`Config.Extensions`. Its handler is set once the app exists.

```go
import (
    "context"
    "log"
    "net/http"

    "go.zerohttp.dev/contrib/extensions/http3/v2"
    zh "go.zerohttp.dev/zerohttp/v2"
)

certFile, keyFile := "cert.pem", "key.pem"

h3Server := http3.New(":8443", nil)

app := zh.New(zh.Config{
    TLS: zh.TLSConfig{
        Addr:     ":8443",
        CertFile: certFile,
        KeyFile:  keyFile,
    },
    Extensions: zh.ExtensionsConfig{HTTP3Server: h3Server},
})
h3Server.Handler = app

app.GET("/", zh.HandlerFunc(func(w http.ResponseWriter, r *http.Request) error {
    _, err := w.Write([]byte("Hello over HTTP/3!\n"))
    return err
}))

log.Fatal(app.Start(context.Background()))
```

HTTP/3 starts automatically alongside HTTPS, and zerohttp shuts both down
together. `SetHTTP3Server` and `StartTLS` no longer exist in v2.

For automatic certificates, build the server with the same manager used by the
rest of the application:

```go
h3Server := http3.NewWithAutocert(":443", nil, mgr)
app := zh.New(zh.Config{
    TLS:        zh.TLSConfig{Addr: ":443"},
    Extensions: zh.ExtensionsConfig{
        AutocertManager: mgr,
        HTTP3Server:     h3Server,
    },
})
h3Server.Handler = app
```

`NewWithAutocert` configures `GetCertificate` and the `h3` ALPN protocol.
Without it, pass a server whose `TLSConfig` already has a certificate source.
`UnderlyingServer` returns the wrapped quic-go server.

When the HTTP/3 and WebTransport extensions use the same QUIC listener, inject
the same adapter and configure `HTTP3Server` or `WebTransportServer`, not both.
zerohttp detects the shared server and starts it once.

## Reference

- [Example](https://github.com/zerohttp-dev/contrib/tree/master/examples/extensions/http3)
- [API reference](https://pkg.go.dev/go.zerohttp.dev/contrib/extensions/http3/v2)
- [zerohttp HTTP/3 interface]({{< ref "/docs/packages/extensions/http3" >}})
