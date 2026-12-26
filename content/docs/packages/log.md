---
title: Logging
weight: 50
---

zerohttp logs through Go's standard [`log/slog`](https://pkg.go.dev/log/slog)
package. `Config.Logger` accepts any `*slog.Logger`; when it is nil, the server
uses `slog.Default()`.

## Default logger

`zh.New()` uses `slog.Default()` unless you provide a logger. `log.NewDefaultLogger`
returns a ready-to-use text logger at Info level:

```go
app := zh.New(zh.Config{
    Logger: log.NewDefaultLogger(),
})
```

## Levels and formatting

Levels and output formatting belong to the slog handler, not to zerohttp. Use a
`slog.LevelVar` when the level must change at runtime:

```go
level := new(slog.LevelVar)
level.Set(slog.LevelDebug)

logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
    Level: level,
}))

app := zh.New(zh.Config{Logger: logger})
```

Changing `level` affects every logger derived from that handler.

## Fields

Pass key/value pairs directly, or use `slog.Attr` helpers:

```go
logger.Info("request completed",
    "method", r.Method,
    "path", r.URL.Path,
    "status", status,
    "duration", time.Since(start),
)

logger.Error("query failed", "error", err)
```

Inside a handler, `log.FromContext(r.Context())` returns the server's logger,
already carrying request context:

```go
logger := log.FromContext(r.Context())
logger.Info("handling request", "user_id", userID)
```

## Request context

The server injects its configured logger into every request context.
`log.WithLogger` attaches one to a context you create yourself:

```go
ctx := log.WithLogger(context.Background(), logger)
```

`log.FromContext` returns `slog.Default()` when the context carries no logger.

## Custom handlers

`Config.Logger` is a `*slog.Logger`, so any logging library with a `slog.Handler`
works. Wrap the handler with `slog.New`:

```go
logger := slog.New(zerologAdapter)
app := zh.New(zh.Config{Logger: logger})
```

The examples repository includes a complete
[zerolog handler](https://github.com/zerohttp-dev/zerohttp/tree/master/examples/third_party/zerolog).

## Standard library bridging

When an API requires a `*log.Logger`, adapt a slog logger with `log.StdLogger`:

```go
server.ErrorLog = log.StdLogger(logger)
```

The returned logger writes at error level.

## Trace correlation

`NewTraceHandler` wraps any `slog.Handler` and adds `trace_id` and `span_id`
attributes when the record context carries a valid active span context. Call
the context-aware logging methods (`InfoContext`, `WarnContext`,
`ErrorContext`, and so on) so the handler receives the request context. The
core framework middleware and router error paths already use these methods.

```go
handler := log.NewTraceHandler(slog.NewJSONHandler(os.Stdout, nil))
logger := slog.New(handler)
app := zh.New(zh.Config{Logger: logger})
```

By default the attributes are `trace_id` and `span_id`. Use `WithTraceIDKey`
and `WithSpanIDKey` to rename them; an empty key disables a field.
`WithTraceFlagsKey` enables an additional field containing the W3C trace flags
as two lowercase hex digits, for example `"01"`; it is disabled by default, and
an empty key leaves it disabled. `WithSampledOnly` omits trace fields for
unsampled contexts.

Configured extractors run first, in order, and the first valid result wins.
When no extractor returns a valid context, the handler falls back to
`trace.SpanContextFromContext`, which checks an active span implementing
`trace.SpanContextProvider` first and then a span context stored in the
context. This lets JSON logs correlate with OpenTelemetry span contexts without
adding an OpenTelemetry dependency to core:

```go
handler := log.NewTraceHandler(
    slog.NewJSONHandler(os.Stdout, nil),
    log.WithTraceContextExtractor(oteltracer.TraceContextFromContext),
)
```

Trace attributes are added inside the active `slog` group, matching normal
slog attribute placement. Records with no valid span context pass through
unchanged.

`NewFanoutHandler` forwards each record to every handler. It reports enabled
when any child is enabled, skips disabled children, clones the record for each
child, and joins child errors with `errors.Join`:

```go
logger := slog.New(log.NewFanoutHandler(otlpHandler, jsonHandler))
```

## API reference

[`log` on pkg.go.dev](https://pkg.go.dev/go.zerohttp.dev/zerohttp/v2/log)
