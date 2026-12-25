---
title: OpenAPI 3.1
weight: 70
---

The `openapi` package generates an OpenAPI 3.1 document from typed handlers and
the same structs used for binding and validation. It emits JSON only: no UI and
no YAML.

## Typed handlers

Declare the request and response types and let the handler bind the request:

```go
type CreateUserRequest struct {
    Name  string `json:"name" validate:"required,min=2"`
    Email string `json:"email" validate:"required,email"`
}

type User struct {
    ID   string `json:"id"`
    Name string `json:"name"`
}

app.POST("/users", openapi.Handler[CreateUserRequest, User](
    openapi.Endpoint{
        Summary: "Create a user",
        Status:  http.StatusCreated,
    },
    func(w http.ResponseWriter, r *http.Request, req *CreateUserRequest) (*User, error) {
        return createUser(req)
    },
))
```

The generated handler binds path parameters, query parameters, and the JSON
body according to the struct tags, and it validates them with the same rules as
`zh.BindAndValidate`.

`Endpoint.Status` defaults to 200, or 204 when the response type is
`openapi.NoContent`. Any other value must be a final status code between 200
and 599; the handler panics otherwise, and `NoContent` responses accept only
zero or 204. Statuses that cannot carry a body (204, 205, and 304) produce an
empty response at runtime and no response content in the document.

## Collecting the document

```go
_, err := openapi.Collect(app, openapi.Config{
    Info: openapi.Info{
        Title:   "Users API",
        Version: "1.0.0",
    },
    ServeDocument: true,
})
if err != nil {
    log.Fatal(err)
}
```

`Collect` walks the router's registered routes, so register routes before
calling it. Set `ServeDocument` to also register a GET route that serves the
document. The default path is `/openapi.json`, or `<mount>/openapi.json` when
every documented route shares a leading `/api`, `/api/vN`, or `/vN` prefix, so
routes under `/api` are served at `/api/openapi.json`.

Set `Config.DocumentPath` to choose the path explicitly. Leave
`ServeDocument` false when you serve `Document.Handler()` yourself.

The resulting document includes schemas derived from your structs and `validate`
tags. It returns an error for undeclared security scheme names and other
inconsistent endpoint configuration.

`Document.Handler` encodes the document once, when it is called. `Collect`
calls it after collection when `ServeDocument` is enabled, so later changes to
the returned document require serving your own handler.

Members of the document's schema are derived from how `encoding/json` actually
encodes each Go type: `json.Marshaler` types are unconstrained, nil slices,
maps, and pointers allow `null`, and `encoding.TextMarshaler` types are
strings. Instantiated generic types are named after their origin type and
shortened type arguments, so `DataResponse[example.com/api.Widget]` becomes
`DataResponse_Widget`. Component names depend only on the Go types, not on
registration order; a collision uses package-qualified names, or a stable hash
suffix when two packages share a name.

## Middleware and wrapping

Middleware passed to a route, added with `Use`, or added with `Pre` is visible
to `Collect` for security inference. If you wrap a typed handler yourself, use
`openapi.Wrap` so the operation metadata survives:

```go
app.GET("/users", openapi.Wrap(
    openapi.Handler[openapi.NoBody, []User](openapi.Endpoint{Summary: "List users"}, listUsers),
    auth,
))
```

`Wrap` takes the same middleware order as a route: the first middleware runs
outermost. `Collect` also follows handlers that implement
`Unwrap() http.Handler`, but middleware that returns a closure without that
method hides the handler unless `Wrap` is used.

## Security schemes

Name the schemes an operation uses:

```go
openapi.Endpoint{
    Summary:  "List users",
    Security: []string{"bearerAuth"},
}
```

Schemes are declared in `openapi.Config`. When a scheme's middleware is in a
route's chain, `Collect` marks the operation as using it automatically. Several
schemes can share one middleware; each becomes an alternative requirement.
`Endpoint.Security` and inferred names must refer to schemes declared in
`Config.Security`; `Collect` returns an error otherwise, and it also rejects
empty or duplicate scheme names.

Inference matches middleware by constructor (its code pointer), not by
instance. Distinct middleware values returned by the same constructor cannot be
told apart. If you use them for different routes (for example, separate admin
and user `jwtauth.New` configurations), attach a path filter to each scheme, or
set `Endpoint.Security` explicitly on those routes.

If a middleware skips some routes, add a path filter so those operations are
not documented as secured. `jwtauth.Config.AppliesTo` implements the check for
`ExcludedPaths`/`IncludedPaths`:

```go
auth := jwtauth.New(jwtCfg)

_, err := openapi.Collect(app, openapi.Config{
    Info: info,
    Security: []openapi.Security{
        openapi.APIKey("cookieAuth", auth, "cookie", "access_token").
            WithPathFilter(jwtCfg.AppliesTo),
    },
})
```

Path filters receive the registered route pattern, which may contain parameters
or wildcards (for example `/api/{version}/notes`), not a concrete request path.
Prefix filters that cross a parameter need to account for the pattern; otherwise
set `Endpoint.Security` explicitly on that operation.

See
[`examples/core/openapi`](https://github.com/zerohttp-dev/zerohttp/tree/master/examples/core/openapi)
for a complete example, or start with the
[Quick Start with OpenAPI]({{< ref "/docs/getting-started/quick-start-openapi" >}}).

## Pagination

Embed `pagination.Request` in the request type and mark the endpoint as
paginated. The marker documents the response headers that
`pagination.WriteHeaders` writes:

```go
type ListUsersRequest struct {
    pagination.Request
}

app.GET("/users", openapi.Handler[ListUsersRequest, []User](
    openapi.Endpoint{Summary: "List users", Paginated: true},
    func(w http.ResponseWriter, r *http.Request, req *ListUsersRequest) (*[]User, error) {
        limit, offset := req.Params().LimitSkip()
        users, total := listUsers(limit, offset)
        req.Params().WriteHeaders(w, r.URL, total)
        return &users, nil
    },
))
```

`Endpoint.Paginated` adds `X-Total`, `X-Total-Pages`, `X-Page`, `X-Per-Page`,
`X-Prev-Page`, `X-Next-Page`, and `Link` to the success response.
`clientgen` uses those headers to generate typed metadata and page iterators
for the client. See [Generated clients]({{< ref "/docs/packages/clientgen" >}}).

## Client contract flags

Several `Endpoint` fields document behavior from zerohttp middleware and
packages so generated clients can expose it as typed API:

| Field | Documents |
|---|---|
| `Paginated` | `X-Total`, `X-Total-Pages`, `X-Page`, `X-Per-Page`, `X-Prev-Page`, `X-Next-Page`, and `Link` response headers. |
| `Idempotent` | `Idempotency-Key` request header and `X-Idempotency-Replay` response header. |
| `Conditional` | `If-None-Match` and `If-Match` request headers, `ETag`, a 304 response for GET and HEAD, and a 412 response for failed preconditions. |
| `Prefer` | `Prefer` request header and `Preference-Applied` response header. |
| `RateLimited` | Standard `RateLimit-*` and legacy `X-RateLimit-*` response headers, plus a 429 response with `Retry-After`. |

Generated clients turn these into typed parameter fields, typed result fields,
page iterators, SSE streams, retry-safe idempotency keys, and conditional
results with `ETag` and `NotModified`.

## Generating a client

The same document generates a standalone typed Go or TypeScript client. The
server passes the collected document to `clientgen.Generate`, so generation
does not depend on a separate spec file:

```go
doc, err := openapi.Collect(app, openapi.Config{Info: info})
if err != nil {
    log.Fatal(err)
}
err = clientgen.Generate(doc, clientgen.Options{
    Out:     "../users-sdk/usersapi",
    Package: "usersapi",
})
```

Set `Language: "ts"` to generate a TypeScript client instead. Generated clients
cover models, media types, streaming, parameter styles, server overrides,
security requirements, typed results, typed errors, CSRF, and session refresh.
Go clients depend only on the standard library and `go.zerohttp.dev/client/v2`;
TypeScript clients depend only on `@zerohttp/client`. See
[Generated clients]({{< ref "/docs/packages/clientgen" >}}) for the full
guide.
