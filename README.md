# zerohttp documentation

[![CI](https://github.com/zerohttp-dev/docs/actions/workflows/docs.yaml/badge.svg)](https://github.com/zerohttp-dev/docs/actions/workflows/docs.yaml)

The zerohttp documentation site, built with Hugo and the Hextra theme. It
covers the core v2 framework, the config package, and the contrib adapters.

## Development

Requires Go 1.27 or later and Hugo 0.157 or later.

```sh
make serve
```

`make build` writes the minified site to `public/`.

## Checks

`tools/snippets` extracts every fenced Go snippet. Fragments must parse, and
complete programs are type-checked against the core module. `tools/configreference`
regenerates and checks the configuration reference against the core `config.go`.

Run both against a core checkout:

```sh
ZEROHTTP_CORE="$HOME/src/zerohttp" go test ./tools/...
```

The `docs` workflow does the same against a fresh core checkout, and deploys
`master` to GitHub Pages.

## Deployment

New module versions under `go.zerohttp.dev` are resolved through the vanity
host, so releasing a new version requires that host to be reachable. Versions
already cached by the module proxy do not depend on it.
