---
title: Security Headers
weight: 310
---

Security header middleware. Includes [RFC 6797](https://www.rfc-editor.org/rfc/rfc6797.html) HSTS and [Content Security Policy](https://www.w3.org/TR/CSP3/).

## Usage

```go
// Use defaults (recommended security headers)
app.Use(securityheaders.New())
```

## Configuration

| Field | Default | Description |
|---|---|---|
| `ContentSecurityPolicy` | "default-src 'none'; script-src 'self'; connect-src 'self'; img-src 'self'; style-src 'self'; base-uri 'none'; object-src 'none'; frame-src 'none'; worker-src 'none'; frame-ancestors 'none'; form-action 'self';" | ContentSecurityPolicy sets the `Content-Security-Policy` header. Use "{{nonce}}" placeholder to enable nonce generation (e.g., script-src 'nonce-{{nonce}}'). Use `DefaultCSP` and `CSPBuilder` to customize the default policy without copying the full string. |
| `ContentSecurityPolicyReportOnly` | false | ContentSecurityPolicyReportOnly sets the policy in report-only mode. |
| `ContentSecurityPolicyNonceEnabled` | false | ContentSecurityPolicyNonceEnabled generates a unique nonce per request when true. The nonce replaces "{{nonce}}" in the CSP header and is stored in context. |
| `ContentSecurityPolicyNonceContextKey` | CSPNonceContextKey | ContentSecurityPolicyNonceContextKey overrides the default context key for storing the nonce. |
| `CrossOriginEmbedderPolicy` | "require-corp" | CrossOriginEmbedderPolicy sets the `Cross-Origin-Embedder-Policy` header. |
| `CrossOriginOpenerPolicy` | "same-origin" | CrossOriginOpenerPolicy sets the `Cross-Origin-Opener-Policy` header. |
| `CrossOriginResourcePolicy` | "same-origin" | CrossOriginResourcePolicy sets the `Cross-Origin-Resource-Policy` header. |
| `PermissionsPolicy` | permission policy features (accelerometer, camera, geolocation, etc.) | PermissionsPolicy sets the `Permissions-Policy` header. |
| `ReferrerPolicy` | "no-referrer" | ReferrerPolicy sets the `Referrer-Policy` header. |
| `Server` | "" (hidden) | Server sets the `Server` header. Use empty string to hide server info. |
| `StrictTransportSecurity` | MaxAge=0 (disabled), IncludeSubdomains=false, PreloadEnabled=false | StrictTransportSecurity configures HSTS header. |
| `TrustForwardedProto` | false | TrustForwardedProto trusts X-Forwarded-Proto and X-Forwarded-Protocol when deciding whether a request is HTTPS. Enable it only when a trusted proxy sets those headers. |
| `XContentTypeOptions` | "nosniff" | XContentTypeOptions sets the `X-Content-Type-Options` header. |
| `XFrameOptions` | "DENY" | XFrameOptions sets the `X-Frame-Options` header. |
| `DisableHeaders` | [] | DisableHeaders lists header names to omit, even when their value is set. Names are compared case-insensitively. This is useful for disabling a secure-by-default header without clearing its configured value. |
| `ExcludedPaths` | [] | ExcludedPaths contains paths to skip security headers. Supports exact matches, prefixes (ending with /), and wildcards (ending with *). Cannot be used with IncludedPaths - setting both will panic. |
| `IncludedPaths` | [] | IncludedPaths contains paths where security headers are explicitly applied. If set, security headers will only be set for paths matching these patterns. Supports exact matches, prefixes (ending with /), and wildcards (ending with *). If empty, security headers apply to all paths (subject to ExcludedPaths). Cannot be used with ExcludedPaths - setting both will panic. |

## CSP builder

The default policy is a long string. To customize it without copying the whole
value, start from `DefaultCSP()` and change only the directives you need:

```go
csp := securityheaders.DefaultCSP().
    Add(securityheaders.DirectiveImgSrc, "https://cdn.example.com").
    Add(securityheaders.DirectiveScriptSrc, "https://cdn.example.com")

app.Use(securityheaders.New(securityheaders.Config{
    ContentSecurityPolicy: csp.String(),
}))
```

`Add` appends sources to a directive, creating it when missing. The named
setters (`DefaultSrc`, `ScriptSrc`, `StyleSrc`, `ImgSrc`, `ConnectSrc`, ...)
replace a directive's source list, and `NewCSP()` starts from an empty policy:

```go
csp := securityheaders.NewCSP().
    DefaultSrc(securityheaders.CSPSelf).
    ScriptSrc(securityheaders.CSPSelf).
    StyleSrc(securityheaders.CSPSelf, securityheaders.CSPUnsafeInline).
    String()
```

Directive names are also exported as constants, such as `DirectiveImgSrc`,
`DirectiveScriptSrc`, and `DirectiveFrameAncestors`, for use with `Add`,
`Remove`, `Has`, and `Sources`.

Common source expressions are exported as constants, including `CSPSelf`,
`CSPNone`, `CSPUnsafeInline`, `CSPUnsafeEval`, `CSPStrictDynamic`,
`CSPWildcard`, and scheme sources such as `CSPSchemeHTTPS`, `CSPSchemeWS`, and
`CSPSchemeData`.

Directive names are case-insensitive. Keyword and scheme sources are
normalized to lowercase, duplicate sources are ignored, and the `'none'`
keyword is dropped when other sources are present.

To use a nonce with the builder, pass `CSPNonceSource` and enable nonce
generation:

```go
csp := securityheaders.NewCSP().
    DefaultSrc(securityheaders.CSPSelf).
    ScriptSrc(securityheaders.CSPNonceSource).
    String()

app.Use(securityheaders.New(securityheaders.Config{
    ContentSecurityPolicy:             csp,
    ContentSecurityPolicyNonceEnabled: true,
}))
```

Assign the result with `.String()`; `CSPBuilder` implements `fmt.Stringer` but
`ContentSecurityPolicy` is a plain string field.

## Defaults

The middleware sets CSP, Cross-Origin-*, Permissions-Policy, Referrer-Policy,
X-Content-Type-Options, and X-Frame-Options. HSTS stays disabled until
`StrictTransportSecurity.MaxAge` is set.

The default CSP is `default-src 'none'; ...; base-uri 'none'; object-src 'none'; ...`
and the default `X-Frame-Options` is `DENY`, which matches the CSP
`frame-ancestors 'none'` directive. Keep the two consistent when you override
either one.

## HSTS

HSTS is sent only on HTTPS requests. Forwarded protocol headers are ignored
unless `TrustForwardedProto` is enabled, so a client cannot make a plain HTTP
response look secure. `includeSubDomains` is opt-in through
`StrictTransportSecurity.IncludeSubdomains`; enable it only when every
subdomain is served over HTTPS.
