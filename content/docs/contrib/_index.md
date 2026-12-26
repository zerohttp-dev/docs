---
title: Contrib
weight: 5
---

`zerohttp-contrib` collects optional integrations built on top of zerohttp.
They ship separately so the core stays dependency-free, and every leaf is an
independent Go module, so an application imports only the pieces it uses.

## Start here

{{< cards >}}
  {{< card link="/docs/config" title="Config" icon="code" >}}
  {{< card link="extensions" title="Extensions" icon="server" >}}
  {{< card link="middleware" title="Middleware backends" icon="lightning-bolt" >}}
  {{< card link="metrics" title="Metrics" icon="chart-bar" >}}
  {{< card link="log" title="Logging" icon="document-text" >}}
  {{< card link="observability" title="Observability" icon="beaker" >}}
  {{< card link="sse" title="SSE" icon="rss" >}}
  {{< card link="storage" title="Storage" icon="shield-check" >}}
  {{< card link="examples" title="Examples" icon="terminal" >}}
{{< /cards >}}

## Install

Every contrib leaf ends in `/v2` and is tagged on its own schedule:

```shell
go get go.zerohttp.dev/contrib/extensions/http3/v2
go get go.zerohttp.dev/contrib/extensions/websocket/v2
go get go.zerohttp.dev/contrib/middleware/cache/redis/v2
go get go.zerohttp.dev/contrib/middleware/jwtauth/jwx/v2
go get go.zerohttp.dev/contrib/metrics/otel/v2
go get go.zerohttp.dev/contrib/log/otel/otlp/v2
go get go.zerohttp.dev/contrib/observability/otel/v2
go get go.zerohttp.dev/contrib/sse/redis/v2
go get go.zerohttp.dev/contrib/storage/redis/v2
```

Configuration is its own module:

```shell
go get go.zerohttp.dev/config/v2
```

## Repository

- [zerohttp-contrib on GitHub](https://github.com/zerohttp-dev/contrib)
- [Module API reference](https://pkg.go.dev/go.zerohttp.dev/contrib)
- [Configuration API reference](https://pkg.go.dev/go.zerohttp.dev/config/v2)
