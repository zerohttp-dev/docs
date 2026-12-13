# zerohttp documentation

The zerohttp documentation site, built with Hugo and the Hextra theme. It
covers the core v2 framework, the config package, and the contrib adapters.

## Development

Requires Go 1.27 or later and Hugo 0.157 or later.

```sh
make serve
```

`make build` writes the minified site to `public/`.

## Snippets

Every fenced Go snippet is checked by `tools/snippets`. Fragments must parse.
Complete programs are type-checked against the core v2 module:

```sh
ZEROHTTP_CORE="$HOME/src/zerohttp" go test ./tools/snippets
```

The `docs` workflow does both against a fresh core checkout, and deploys
`master` to GitHub Pages.
