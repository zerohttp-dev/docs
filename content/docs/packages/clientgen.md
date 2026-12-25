---
title: Generated clients
weight: 72
---

The `openapi/clientgen` package generates a standalone, typed Go or TypeScript
client from a zerohttp OpenAPI 3.1 document. Generated clients depend only on a
small runtime, so they can live in a separate repository. Go clients use the
standard library and `go.zerohttp.dev/client/v2`; TypeScript clients call
`fetch` through `@zerohttp/client`.

The same handler types that produce the OpenAPI document produce the clients.
Models, parameters, response statuses, documented errors, security schemes, and
cookie-session behavior stay aligned without a checked-in spec.

## Generate

The server owns generation. It already has the document after
`openapi.Collect`, so generation is a direct call:

```go
doc, err := openapi.Collect(app, openapi.Config{Info: info})
if err != nil {
    log.Fatal(err)
}
err = clientgen.Generate(doc, clientgen.Options{
    Out:     "../users-sdk/usersapi",
    Package: "usersapi",
})
if err != nil {
    log.Fatal(err)
}
```

Run this from a small command in the server repository or at build time. `Out`
may point at a checkout of a separate SDK repository. The output is
deterministic: a client, models, parameter structs, package documentation, a
lock file, and a `go.mod` when the output is itself a module root. Set
`Options.IncludeDocument` to also copy the input `openapi.json`; the lock file
already records the document hash.

Go output is the default. Set `Language: "ts"` to generate a TypeScript client
instead. `Package` and `Module` apply only to Go output. Request bodies default
to JSON, then form, multipart, text, and binary. Set
`Options.RequestMediaType` to prefer a declared type; other operations keep the
default order.

## Use the Go client

```go
c, err := usersapi.NewClient(
    zhclient.WithBaseURL("https://api.example.com"),
    zhclient.WithSecurityBearerToken(usersapi.SecurityBearerAuth, token),
)
if err != nil {
    return err
}

user, err := c.GetUser(ctx, 42)
if err != nil {
    if apiErr, ok := errors.AsType[*usersapi.GetUserError](err); ok && apiErr.Status404 != nil {
        return apiErr.Status404
    }
    return err
}
```

Path parameters are positional. Query, header, and cookie parameters are
grouped into an `<Operation>Params` struct. Optional parameters and fields are
pointers or `zhclient.Optional[T]`, which distinguishes absent, null, and zero
values.

## Use the TypeScript client

Set `Language: "ts"` to generate an ES module TypeScript client:

```go
err := clientgen.Generate(doc, clientgen.Options{
    Language: "ts",
    Out:      "../web/src/api/generated",
})
```

Generation writes `client.gen.ts`, `models.gen.ts`, `params.gen.ts`,
`results.gen.ts`, `errors.gen.ts`, `index.gen.ts`, and `zhclient.lock`. The
output compiles with `tsc --strict --noEmit` and has no runtime dependencies
beyond `@zerohttp/client`. Set `Options.IncludeDocument` to also write
`openapi.json`.

The runtime is source-only for now and is not published to npm. Build it from
[`openapi/clientgen/tsclient`](https://github.com/zerohttp-dev/zerohttp/tree/master/openapi/clientgen/tsclient)
and install it with a file or workspace dependency. The package keeps its
`@zerohttp/client` name, so generated imports resolve without further
configuration:

```json
{
  "dependencies": {
    "@zerohttp/client": "file:../zerohttp/openapi/clientgen/tsclient"
  }
}
```

If the runtime is packaged under another name, set `Options.RuntimeImport` to
the specifier generated code should import.

```ts
import { Client, GetUserError } from "./generated/index.gen.js"
import { bearerAuth } from "@zerohttp/client"

const client = new Client({
  baseUrl: "https://api.example.com",
  auth: bearerAuth(token),
})

try {
  const user = await client.getUser(42)
} catch (error) {
  if (error instanceof GetUserError && error.status404) {
    // error.status404 is the decoded Problem Details body.
  }
}
```

Path parameters are positional. Query, header, and cookie parameters form a
`Params.<Operation>Params` interface, a request body is the `body` argument,
and an optional final argument carries per-call `headers` and an `AbortSignal`.
`Client` accepts the runtime's `HttpClientOptions`, including `headers`,
`credentials`, `auth`, request and response interceptors, and a custom `fetch`.
`client.http` exposes the underlying runtime for direct requests.

Cookie sessions are configured on the client:

```ts
import { Client } from "./generated/index.gen.js"
import { browserRefreshCoordinator } from "@zerohttp/client"

const client = new Client({
  baseUrl: "https://api.example.com",
  csrf: { tokenPath: "/api/csrf" },
  refresh: {
    path: "/api/auth/refresh",
    authPaths: ["/api/auth/"],
    coordinator: browserRefreshCoordinator({
      lockName: "my-app:refresh",
      storageKey: "my-app:last-refresh",
    }),
  },
  onUnauthorized: () => clearSession(),
})
```

The runtime adds the CSRF token to unsafe requests, captures rotated tokens,
refetches and retries after CSRF rejections, and refreshes on 401. Managed
session behavior is scoped to the request's effective base URL, so
operation-level servers on other hosts are sent unchanged. Without a client
base URL, each per-request base URL keeps separate token and refresh state. A
session request that sends or fetches a CSRF token does not follow a redirect;
TypeScript reports `RedirectError`. The browser coordinator serializes
refreshes across tabs with Web Locks and localStorage, and its default names
are scoped by session origin and refresh path.

TypeScript output covers the same document features as Go output, including
typed results and errors, streaming and Server-Sent Events, pagination
iterators, cookies, multipart bodies, security, CSRF, and session refresh.
Differences follow the language: `date-time` is a `string`, `byte` is a base64
`string`, `binary` is `Uint8Array | Blob`, and unconstrained schemas are
`unknown`. Cookie jars are browser-native, and automatic retries beyond CSRF
and session refresh remain Go-only.

## What is generated

- Models for objects, enums, `allOf`, mixed `additionalProperties`, boolean
  schemas, and discriminated `oneOf` unions. Go preserves ambiguous `oneOf`,
  `anyOf`, and multi-type schemas as raw JSON; TypeScript renders them as
  unions.
- Resolved component references for parameters, request bodies, response
  headers, and responses.
- `<Type>Input` and `<Type>Output` variants when `readOnly` and `writeOnly`
  fields make the two directions differ.
- JSON, form, multipart, text, binary, and streaming request bodies, and JSON,
  text, and streaming responses.
- Path, query, header, and cookie parameters, including `spaceDelimited`,
  `pipeDelimited`, `deepObject`, `simple`, `explode`, and `allowReserved`.
- Server variables and operation-level server overrides.
- Bearer, basic, API-key, OAuth2, and OIDC security, with scopes and OR/AND
  requirements.
- Typed results for multiple success statuses and response headers.
- Typed page results and page iterators for operations marked
  `openapi.Endpoint.Paginated`.
- Typed Server-Sent Events for annotated `text/event-stream` responses.
- Idempotency keys, conditional 304 results, Prefer headers, and rate limit
  metadata for endpoints that opt into those contracts.
- Typed errors for every documented non-2xx response, including status ranges
  and `default`.

A documented non-2xx response produces an error type that wraps
`*zhclient.Error`:

```go
if apiErr, ok := errors.AsType[*usersapi.GetUserError](err); ok {
    apiErr.Base.IsStatus(http.StatusNotFound)
    apiErr.Base.Header.Get("Retry-After")
    apiErr.Status404
    apiErr.Default
}
```

JSON and text error bodies are decoded. Binary error bodies remain available
through `apiErr.Base.Body`. In TypeScript, generated error types extend
`ApiError`, so `instanceof ApiError` and the inherited status, headers, body,
and problem fields work for documented failures.

## Request bodies

Form and multipart bodies accept nested objects and arrays. Nested values are
JSON text using JSON field names. Arrays repeat by default, and `encoding`
style or explode can join them with commas, spaces, or pipes. Multipart file
members honor an encoding content type. Unsupported encoding fields and nested
arrays fail generation.

## Validation

Generation fails instead of guessing. It rejects callbacks, response links,
header or parameter `content` objects, webhooks, path item components, response
encoding, non-scalar text bodies, and unrecognized schema keywords, with JSON
pointer diagnostics.

## Streaming

A binary or streaming response returns `*zhclient.Stream`. The caller reads and
closes `Body`:

```go
stream, err := c.DownloadFile(ctx, id)
if err != nil {
    return err
}
defer stream.Close()

_, err = io.Copy(dst, stream.Body)
```

A streaming request body is an `io.Reader`. It cannot be replayed, so it
disables CSRF retry, session refresh, and request retries for that call.

## Pagination

Mark a typed route with `openapi.Endpoint.Paginated` to document the response
headers written by the server's `pagination` package. When the list operation
also takes a `page` query parameter, the generated client returns an
`<Operation>Result` with typed header fields, a `Pagination` method, and an
`<Operation>Pages` iterator:

```go
users, err := zhpagination.Collect(c.ListUsersPages(ctx, params))
if err != nil {
    return err
}
```

`Pagination` reads `X-Total`, `X-Total-Pages`, `X-Page`, and `X-Per-Page`, and
derives previous and next navigation when the optional headers are absent. The
iterator follows the reported next page, never mutates the caller's params, and
stops when no valid next page remains or a page request returns 304 Not
Modified. `zhpagination.FromHeader` parses the same metadata from an
`http.Header` directly.

## Server-sent events

A `text/event-stream` response with a schema becomes a typed
`*zhsse.Stream[T]`. It decodes the SSE wire format, ignores comments and
heartbeats, tracks `Last-Event-ID`, and reconnects using the server's retry
delay:

```go
stream, err := c.ListEvents(ctx, params)
if err != nil {
    return err
}
defer stream.Close()

for event, err := range stream.Events() {
    if err != nil {
        return err
    }
    handle(event.Name, event.Data)
}
```

Event data decoding follows the declared schema: string schemas decode raw
data, byte schemas use `zhsse.Bytes`, and other schemas use `zhsse.JSON[T]`.
The reconnect request sends `Last-Event-ID` only when an event ID was seen.
Without a schema, the method keeps returning the raw `*zhclient.Stream`.

## Idempotency and conditional requests

`openapi.Endpoint.Idempotent` documents `Idempotency-Key` and
`X-Idempotency-Replay`. Generated methods create a key with
`zhclient.NewIdempotencyKey` when the caller does not supply one, and retries
reuse it.

`openapi.Endpoint.Conditional` documents `If-None-Match`, `If-Match`, `ETag`, a
304 response for GET and HEAD, and a 412 response for failed preconditions.
Generated results expose `ETag` and `NotModified`, and a 304 is returned as a
successful result.

## Preferences, rate limits, and versioning

`openapi.Endpoint.Prefer` documents `Prefer` and `Preference-Applied`; the
`prefer` runtime package builds and parses values. `openapi.Endpoint.RateLimited`
documents standard and legacy rate limit headers on successful responses and
the 429 rejection response with `Retry-After`. Generated results expose
`RateLimitInfo` backed by the `ratelimit` runtime package, and generated error
types expose the same method for throttled calls.

Use `zhclient.WithAPIVersion("v2")` or
`zhclient.WithAPIVersionHeader(name, version)` for header negotiation, and
`zhclient.WithAccept(mediaType)` for vendor media type negotiation.

## Drift detection

Commit generated output and run the same generation with `Check` in the
server's CI:

```go
err := clientgen.Generate(doc, clientgen.Options{
    Out:     "../users-sdk/usersapi",
    Package: "usersapi",
    Check:   true,
})
```

`Check` reads the existing files and fails with the list of missing or
out-of-date outputs. It never writes.

## Publish an SDK

A generated client is a normal Go module. Keep the generated package in an SDK
repository, commit the lock file and generated output, check drift from the
server's CI, and tag releases such as `usersapi/v1.2.0`. Generated code records
its minimum runtime version in `go.mod` and `zhclient.lock`; bump
`go.zerohttp.dev/client/v2` deliberately.

TypeScript output follows the same workflow: commit the generated files with
the web client, check drift, and add `@zerohttp/client` as a dependency. The
runtime is source-only for now, so use a file or workspace dependency, or set
`RuntimeImport` when it is packaged under another name. `zhclient.lock` records
the TypeScript runtime version the output was generated against.

The repository includes a
[complete SDK repository example](https://github.com/zerohttp-dev/zerohttp/tree/master/examples/sdk_repository)
and a [generator guide](https://github.com/zerohttp-dev/zerohttp/tree/master/openapi/clientgen).

See [OpenAPI 3.1]({{< ref "/docs/packages/openapi" >}}) for generating the
document itself.
