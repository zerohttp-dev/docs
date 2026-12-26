---
title: WebSocket
weight: 3
---

The WebSocket extension wraps `gorilla/websocket` and implements zerohttp's
minimal upgrader and connection interfaces.

```shell
go get go.zerohttp.dev/contrib/extensions/websocket/v2
go get github.com/gorilla/websocket
```

## Usage

```go
import (
    "fmt"
    "log"
    "net/http"

    "github.com/gorilla/websocket"
    zcws "go.zerohttp.dev/contrib/extensions/websocket/v2"
    zh "go.zerohttp.dev/zerohttp/v2"
)

upgrader := zcws.NewUpgrader(&websocket.Upgrader{})

app := zh.New(zh.Config{
    Extensions: zh.ExtensionsConfig{
        WebSocketUpgrader: upgrader,
    },
})

app.GET("/ws", zh.HandlerFunc(func(w http.ResponseWriter, r *http.Request) error {
    ws, err := upgrader.Upgrade(w, r)
    if err != nil {
        return err
    }
    defer func() { _ = ws.Close() }()

    // ReadMessage rejects messages above the current limit. The adapter
    // defaults to 1 MiB.
    ws.SetReadLimit(1 << 20)

    for {
        messageType, msg, err := ws.ReadMessage(r.Context())
        if err != nil {
            return nil
        }
        if err := ws.WriteMessage(r.Context(), messageType, msg); err != nil {
            return nil
        }
    }
}))
```

`NewUpgrader(nil)` uses gorilla's default upgrader. The returned `Conn`
implements `ReadMessage`, `WriteMessage`, `SetReadLimit`, `SetReadDeadline`,
`SetWriteDeadline`, `Close`, and `RemoteAddr`. Reads and writes honor the
request context, so a canceled request unblocks a waiting read or write.

The adapter caps a single message at 1 MiB by default. Call `SetReadLimit` to
raise or lower the limit before reading from untrusted peers.

Leave `websocket.Upgrader.CheckOrigin` unset to keep gorilla's same-origin
check. Returning `true` for every request lets any website open a connection
with the user's cookies; only do that when the handler authenticates the
connection independently.

Exclude WebSocket routes from middleware that assumes short-lived requests,
such as timeouts and bulkheads.

## Reference

- [Example](https://github.com/zerohttp-dev/contrib/tree/master/examples/extensions/websocket)
- [API reference](https://pkg.go.dev/go.zerohttp.dev/contrib/extensions/websocket/v2)
- [zerohttp WebSocket interface]({{< ref "/docs/packages/extensions/websocket" >}})
