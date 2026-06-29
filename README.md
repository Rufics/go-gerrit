# go-gerrit — Gerrit Code Review REST API client

A production-grade, dependency-free Go client for the
[Gerrit REST API](https://gerrit-review.googlesource.com/Documentation/rest-api.html),
built for high-load and zero-trust environments.

```sh
go get github.com/rufics/go-gerrit
```

```go
import gerrit "github.com/rufics/go-gerrit"
```

## Features

- **Context-first** — every call takes a `context.Context` for cancellation and deadlines.
- **Spec-aligned auth** — HTTP Basic and the `access_token` query parameter over Gerrit's
  `/a/` namespace, **resolved once at construction** (no per-request credential work). mTLS at
  the transport layer; or plug a custom `Authenticator` (e.g. OAuth bearer for SSO-fronted
  Gerrit) via `WithAuth`.
- **Low allocation** — pooled response-read and request-marshal buffers, compact-JSON (`pp=0`)
  requests, `Content-Length`-sized reads, and **streaming downloads** for large files.
- **Big-data friendly** — page-callback iterators (`QueryIter`), `QueryAll`/`ListAll`, the
  `no-limit` flag, and multi-query (`QueryMulti`) for large result sets.
- **Resilient transport** — automatic retries with jittered exponential backoff, `Retry-After`
  support, retries limited to idempotent requests by default, and a client-side token-bucket
  rate limiter.
- **Hardened by default** — TLS 1.2+ minimum, connection-pool tuning, bounded response reads,
  and credential redaction in logs and errors.
- **Observability** — structured logging via `log/slog` and an `Observer` hook for
  metrics/tracing, with no hard third-party dependency.
- **Broad coverage** — Access, Accounts, Changes (incl. revisions, reviewers, edits), Config,
  Groups, Plugins, Projects (incl. branches, tags, commits, dashboards, labels,
  submit-requirements), and Documentation.
- **Standard library only.**

## Quick start

```go
c, err := gerrit.New("https://gerrit.example.com",
    gerrit.WithBasicAuth("svc-bot", os.Getenv("GERRIT_HTTP_TOKEN")),
    gerrit.WithRetry(gerrit.RetryPolicy{MaxAttempts: 4}),
    gerrit.WithRateLimit(20 /* rps */, 40 /* burst */),
    gerrit.WithLogger(slog.Default()),
)
if err != nil {
    return err
}

ctx := context.Background()

changes, err := c.Changes().QueryAll(ctx, "status:open owner:self", "CURRENT_REVISION")
acct, err := c.Accounts().GetSelf(ctx)
projs, err := c.Projects().List(ctx, gerrit.ProjectListOptions{Type: "ALL"})

_, err = c.Changes().SetReview(ctx, "myproject~main~I123", "current", gerrit.ReviewInput{
    Message: "LGTM",
    Labels:  map[string]int{"Code-Review": 2},
})
```

## Authentication

Only Gerrit's documented schemes are built in (Basic + `access_token`); anything else
(OAuth bearer, Kerberos/SPNEGO, session cookies for an SSO-fronted Gerrit) plugs in via
`WithAuth(Authenticator)`.

| Option | Mechanism |
| ------ | --------- |
| `WithBasicAuth(user, pass)` | HTTP Basic with the account's HTTP/auth token (Gerrit's primary documented method) |
| `WithAccessToken(tok)` | Gerrit's documented `access_token` query parameter |
| `WithClientCertificate(cert)` / `WithRootCAs(pool)` / `WithTLSConfig(cfg)` | mutual TLS / pinned CAs |
| `WithAuth(a)` | any custom `Authenticator` (OAuth bearer, SPNEGO, cookie, …) |
| `WithAnonymous()` | no credentials (public, read-only) |

### Large result sets & downloads

```go
// Stream pages without holding the whole result set in memory:
err := c.Changes().QueryIter(ctx, "status:merged", gerrit.ListOptions{NoLimit: true},
    func(page []gerrit.ChangeInfo) error { /* process page */ return nil })

// Stream a large file/patch instead of buffering it:
r, err := c.Changes().GetContentReader(ctx, changeID, "current", "path/to/file")
defer r.Close()
io.Copy(dst, r)
```

## Error handling

HTTP failures return `*APIError`, which also matches the package sentinels through `errors.Is`:

```go
_, err := c.Changes().Get(ctx, id)
switch {
case err == nil:
    // ok
case gerrit.IsNotFound(err):        // == errors.Is(err, gerrit.ErrNotFound)
    // 404
case errors.Is(err, gerrit.ErrUnauthorized):
    // 401
}
```

Sentinels: `ErrBadRequest`, `ErrUnauthorized`, `ErrForbidden`, `ErrNotFound`, `ErrConflict`,
`ErrPreconditionFailed`, `ErrRateLimited`, `ErrServer`. Helpers: `IsNotFound`, `IsForbidden`,
`IsConflict`, `IsUnauthorized`, `IsPreconditionFailed`, `IsRateLimited`, plus `AsAPIError` and
`HTTPStatus`.

## Production knobs

| Option | Purpose |
| ------ | ------- |
| `WithRetry(RetryPolicy{...})` | attempts, backoff, retryable statuses, `Retry-After` |
| `WithRateLimit(rps, burst)` | client-side token-bucket limiting |
| `WithTimeout(d)` | per-request timeout on the default client |
| `WithMaxResponseBytes(n)` | bound response memory |
| `WithLogger(*slog.Logger)` | debug request logging (credentials redacted) |
| `WithObserver(Observer)` | bridge request lifecycle to metrics/tracing |
| `WithHTTPClient` / `WithTransport` | bring your own transport |
| `WithUserAgent`, `WithRequestIDFunc` | identification & correlation |

Retries are applied to `GET`/`HEAD`/`PUT`/`DELETE` by default; `POST` is retried only on
pre-send (dial) failures to avoid duplicate side effects.

## Testing

The package is covered by table-driven tests using `httptest` servers and fault-injecting
transports (auth prefixing, XSSI handling, error/sentinel mapping, retries, rate limiting,
pagination, redaction). Run them with:

```sh
go test ./...
```

### Code coverage

The suite holds the package at **100% statement coverage**. To check it:

```sh
# Quick summary percentage
go test -cover ./...

# Write a coverage profile and print the total
go test -covermode=set -coverprofile=cover.out ./...
go tool cover -func=cover.out | tail -1          # -> total: (statements) 100.0%

# Per-function breakdown (show anything below 100%)
go tool cover -func=cover.out | grep -v 100.0%

# Open an annotated HTML report in the browser
go tool cover -html=cover.out
```

To enforce the threshold in CI, fail the build when coverage drops below 100%:

```sh
go test -covermode=set -coverprofile=cover.out ./...
go tool cover -func=cover.out | awk '/^total:/ {
    sub(/%/, "", $3)
    if ($3+0 < 100) { print "coverage " $3 "% < 100%"; exit 1 }
}'
```

### Concurrency & benchmarks

The pooled buffers are exercised by a `-race` correctness test (many goroutines through one
client, each asserting it decodes its own response) and a parallel `getBuf`/`putBuf` stress
test:

```sh
go test -race ./...
```

Allocation benchmarks (network-isolated via a stub transport, `-benchmem`) and an allocation
flame graph:

```sh
go test -run='^$' -bench=. -benchmem ./...
go test -run='^$' -bench=. -benchmem -memprofile=mem.out ./pkg/gerrit/
go tool pprof -http=: -alloc_space mem.out      # interactive flame graph
go tool pprof -svg -alloc_space mem.out > allocs.svg
```

### Make targets

A root `Makefile` wraps the common workflows — `make help` lists them. Highlights:
`make test`, `make test-race`, `make cover`, `make cover-check` (fails under 100%),
`make bench`, `make flamegraph`, `make vet`, `make fmt-check`, `make lint`, and `make ci`
(the full gate). If the Go toolchain isn't on `PATH`, override it: `make GO=/usr/local/go/bin/go test`.
