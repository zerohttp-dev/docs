---
title: Extensions
weight: 3
---

Extensions implement the optional protocol interfaces defined by zerohttp. Each
leaf wraps one third-party library, so only applications that use the feature
pay for the dependency.

| Extension | Implements | Core interface |
|---|---|---|
| [`autocert`](autocert) | Automatic TLS certificates with `golang.org/x/crypto/acme/autocert` | [Autocert]({{< ref "/docs/packages/extensions/autocert" >}}) |
| [`http3`](http3) | HTTP/3 with `quic-go` | [HTTP/3]({{< ref "/docs/packages/extensions/http3" >}}) |
| [`websocket`](websocket) | WebSocket with `gorilla/websocket` | [WebSocket]({{< ref "/docs/packages/extensions/websocket" >}}) |
| [`webtransport`](webtransport) | WebTransport with `quic-go/webtransport-go` | [WebTransport]({{< ref "/docs/packages/extensions/webtransport" >}}) |

Register extensions through `zh.Config.Extensions`. A server that is created
through `Config` starts and stops with zerohttp; there are no separate `Set`
methods in v2.
