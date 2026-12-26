---
title: WebTransport
weight: 4
---

The WebTransport extension wraps `quic-go/webtransport-go`. WebTransport runs
on HTTP/3 and provides multiplexed streams and datagrams over a single
connection.

```shell
go get go.zerohttp.dev/contrib/extensions/webtransport/v2
go get github.com/quic-go/quic-go
go get github.com/quic-go/webtransport-go
```

## Usage

```go
import (
    "context"
    "crypto/tls"
    "log"
    "net/http"

    "github.com/quic-go/quic-go/http3"
    "github.com/quic-go/webtransport-go"
    zcwt "go.zerohttp.dev/contrib/extensions/webtransport/v2"
    zh "go.zerohttp.dev/zerohttp/v2"
)

certFile, keyFile := "cert.pem", "key.pem"

h3 := &http3.Server{
    Addr: ":8443",
    TLSConfig: &tls.Config{NextProtos: []string{"h3"}},
}

wtServer := zcwt.New(h3)
webtransport.ConfigureHTTP3Server(h3)

app := zh.New(zh.Config{
    TLS: zh.TLSConfig{Addr: ":8443", CertFile: certFile, KeyFile: keyFile},
    Extensions: zh.ExtensionsConfig{WebTransportServer: wtServer},
})
h3.Handler = app

app.CONNECT("/wt", zh.HandlerFunc(func(w http.ResponseWriter, r *http.Request) error {
    sess, err := wtServer.Upgrade(w, r)
    if err != nil {
        return err
    }
    go handleSession(sess)
    return nil
}))

log.Fatal(app.Start(context.Background()))
```

The same HTTP/3 server instance must be handed to `zcwt.New`, configured with
`webtransport.ConfigureHTTP3Server`, and used by zerohttp. webtransport-go keeps
the QUIC connection to session-manager mapping per server instance, so creating
a second server breaks upgrades.

WebTransport requires TLS. Serve it from the same QUIC listener as HTTP/3 when
clients need both protocols. When both extensions wrap the same underlying
server, zerohttp starts it once through the WebTransport extension and skips a
second bind; configure only `WebTransportServer` in that case. `HTTP3Server()`
returns the wrapped server.

Leave `CheckOrigin` unset to keep webtransport-go's same-origin default. The
adapter's `Close` terminates open sessions; webtransport-go has no separate
graceful shutdown.

## Reference

- [Example](https://github.com/zerohttp-dev/contrib/tree/master/examples/extensions/webtransport)
- [API reference](https://pkg.go.dev/go.zerohttp.dev/contrib/extensions/webtransport/v2)
- [zerohttp WebTransport interface]({{< ref "/docs/packages/extensions/webtransport" >}})
