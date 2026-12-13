---
title: Configuration
weight: 1
---

The `config` package loads application configuration from a TOML or YAML file,
environment variables, and command-line flags. It packages the conventions used
by the zerohttp starter and examples.

```shell
go get go.zerohttp.dev/config/v2
```

## Precedence

Values are resolved in this order:

1. Command-line flags
2. Environment variables
3. Config file
4. Defaults

The config file is selected by `--config`, then `<APP>_CONFIG`, then
`WithConfigFile`, then the first file named `config.<ext>` in `.`,
`/etc/<app>/`, and `$HOME/.config/<app>/`. Only the configured type is
searched, so a stray `config.json` cannot replace `config.toml`. For YAML both
`.yaml` and `.yml` are accepted and `.yaml` is preferred. An explicit file with
an unrecognized extension is rejected, while an extensionless explicit file is
read using the configured type.

Environment variables are read once by `Load`. Changing the environment
afterwards does not affect the loader.

## Explicit registration

Register flags and read the resolved values:

```go
import (
    "errors"
    "log"

    "go.zerohttp.dev/config/v2"
)

loader := config.New("myservice")
if err := loader.Bind("addr", "server.addr", ":8080", "HTTP listen address"); err != nil {
    log.Fatal(err)
}
if err := loader.Bind("metrics-enabled", "metrics.enabled", true, "enable Prometheus metrics"); err != nil {
    log.Fatal(err)
}
if err := loader.BindSlice("tags", "tags", []string{"api"}, "service tags"); err != nil {
    log.Fatal(err)
}
if err := loader.BindMap("labels", "labels", map[string]string{"env": "dev"}, "labels"); err != nil {
    log.Fatal(err)
}

if err := loader.Load(); err != nil {
    if errors.Is(err, config.ErrHelp) {
        return
    }
    log.Fatal(err)
}

addr, err := loader.Get[string]("server.addr")
if err != nil {
    log.Fatal(err)
}
enabled, err := loader.Get[bool]("metrics.enabled")
if err != nil {
    log.Fatal(err)
}
tags, err := loader.GetSlice[string]("tags")
if err != nil {
    log.Fatal(err)
}
labels, err := loader.GetStringMap[string]("labels")
if err != nil {
    log.Fatal(err)
}
```

`Bind`, `BindSlice`, and `BindMap` accept the supported scalar, slice element,
and map value types. Named types such as `type Port int` work too.

`Load` resolves and validates every registered value. It returns an error when
a flag, environment variable, or config file value does not fit the registered
type without truncation, for example `300` for an `int8`. `Get` returns
`config.ErrNotSet` when a key has no effective value. `Raw` returns the
undecoded value together with whether it was set.

## Struct registration

A struct drives flags and defaults through `mapstructure`, `flag`, and `usage`
tags:

```go
type Config struct {
    Server struct {
        Addr    string `mapstructure:"addr" flag:"addr" usage:"HTTP listen address"`
        Timeout int    `mapstructure:"timeout" flag:"server-timeout" usage:"request timeout"`
    } `mapstructure:"server"`
    Tags []string `mapstructure:"tags" flag:"-"`
}

cfg := Config{}
cfg.Server.Addr = ":8080"
cfg.Server.Timeout = 30
cfg.Tags = []string{"api"}

loader := config.New("myservice")
if err := loader.Register(&cfg); err != nil {
    log.Fatal(err)
}
if err := loader.Load(); err != nil {
    log.Fatal(err)
}
if err := loader.Unmarshal(&cfg); err != nil {
    log.Fatal(err)
}
```

Flag names default to the lower-cased mapstructure key with dots and
underscores replaced by hyphens. `flag:"name"` overrides the name, `flag:"-"`
skips the flag while keeping the field's default, and `flag:"-"` on a nested
struct skips flags for the whole subtree. Explicit registrations can be mixed
with `Register`; the explicit registration for a key wins.

`Register` creates flags for supported scalars and collections. Fields without
a flag still participate in `Unmarshal`, including values from the config file
and environment. Nil pointer-to-struct subtrees are traversed using zero
values. `time.Time` fields accept RFC 3339 strings from the environment and
config file. Recursive struct types cannot be enumerated and are rejected with
an error.

## Environment variables

The environment prefix is the upper-cased application name. Dots in the config
key become underscores:

```shell
MYSERVICE_SERVER_ADDR=0.0.0.0:8080
MYSERVICE_METRICS_ENABLED=true
```

Slices use comma-separated values or a JSON array:

```shell
MYSERVICE_TAGS=api,worker
MYSERVICE_TAGS='["api","worker"]'
```

Maps use comma-separated `key=value` pairs or a JSON object:

```shell
MYSERVICE_LABELS=env=prod,tier=web
MYSERVICE_LABELS='{"env":"prod","tier":"web"}'
```

Both forms work with the generic getters as well as `Unmarshal`.

## Computed defaults

`IsExplicit` reports whether a key came from a flag, environment variable, or
the config file rather than only from a default. Use it when one setting
depends on another:

```go
if !loader.IsExplicit("server.dev_mode") {
    cfg.Server.DevMode = isLoopback(cfg.Server.Addr)
}
```

## Loader options

| Method | Description |
|---|---|---|
| `WithConfigType("yaml")` | Search for YAML instead of TOML. |
| `WithConfigFile(path)` | Set an explicit config file between `<APP>_CONFIG` and the search paths. |
| `WithSearchPath(path)` | Append to the config file search paths. |
| `WithRequireConfigFile()` | Return an error when no config file is found. |
| `WithStrict()` | Reject config file keys that were not registered. |
| `WithConfigFilePermissionCheck()` | Reject a config file accessible to group or other users. |
| `WithShorthand('a')` | Assign a one-character shorthand to a flag. |
| `WithFlagSet(fs)` | Use a flag set the application already built. |

## API

| Method | Description |
|---|---|---|
| `Bind` | Register a scalar flag and key. |
| `BindSlice` | Register a slice flag and key. |
| `BindMap` | Register a string-keyed map flag and key. |
| `Register` | Create flags and defaults from a struct. |
| `Load` | Parse flags, read the config file, and resolve values. |
| `Unmarshal` | Decode the effective configuration into a struct. |
| `Get[T]` | Read a typed scalar, returning `ErrNotSet` when unset. |
| `GetSlice[T]` | Read a typed slice. |
| `GetStringMap[T]` | Read a typed string-keyed map. |
| `Raw` | Read an undecoded value and whether it was set. |
| `IsExplicit` | Report whether a key came from a source other than a default. |
| `ConfigPath` | Report the config file that was read. |

## Reference

- [zerohttp config on GitHub](https://github.com/zerohttp-dev/config)
- [API reference](https://pkg.go.dev/go.zerohttp.dev/config/v2)
- [zerohttp-starter](https://github.com/zerohttp-dev/starter)
