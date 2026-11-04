# Changelog

All notable changes to this module are documented here. The format follows
[Keep a Changelog](https://keepachangelog.com/en/1.1.0/) and the module adheres
to [Semantic Versioning](https://semver.org/).

## [0.2.0] - 2026-11-04

A hardening release. The exported API is backwards compatible: nothing was
removed or re-signed, and existing code compiles unchanged. Several runtime
behaviours changed, so please read **Upgrade notes** below before updating.

### Security

- The `access_token` credential no longer appears in debug logs, `Observer`
  events, `APIError.URL` / `APIError.Error()`, or the `*url.Error` returned by
  `net/http` on transport failures. Sensitive query parameters
  (`access_token`, `token`, `password`) are masked in every URL the client
  reports.

### Fixed

- **Data race on request bodies.** JSON request bodies were marshalled into a
  pooled buffer that was recycled as soon as the call returned, while
  `net/http` could still be writing that body (a server answering before
  reading the request, or `GetBody` replaying it on a redirect). Request bodies
  are now owned by their request; pooled buffers are only used for reading
  responses.
- **Streaming downloads were cut off after 30 seconds.** The default
  `http.Client.Timeout` applied to the whole exchange, including the body of
  `GetContentReader` / `GetPatchReader`. Timeouts are now enforced per attempt
  through the request context (see Upgrade notes).
- **Rate limiter thundering herd.** Concurrent waiters all woke at the same
  time and raced for a single token. The limiter is now reservation based:
  each waiter takes its own slot and sleeps once, in arrival order, and a
  waiter whose context ends returns its token. Every retry attempt, not only
  the first, is admitted by the limiter.
- An attempt that exceeds `WithTimeout` while the caller's context is still
  live is retried like any other transient failure (idempotent requests only).
- `Projects.Create` and `Groups.Ensure` tolerate a concurrent creator: an HTTP
  409 from the competing creation now yields the existing resource / success
  instead of an error.
- `Groups` methods encode identifiers with the same rules as every other
  service, so pre-encoded group names are no longer double-encoded.

### Added

- `Client.Do`, `Client.DoRaw` and `Client.DoStream` together with the `Request`
  and `RawResponse` types: call plugin endpoints and APIs without a typed
  wrapper through the same pipeline (auth prefix and credentials, rate
  limiting, retries, per-attempt deadline, XSSI stripping, redaction, error
  mapping).
- `EncodeID`, `DecodeBase64Content` and `Base64Reader` helpers for use with the
  request API.
- The default transport sets `ResponseHeaderTimeout` so streaming calls are
  still bounded while waiting for headers.

### Upgrade notes

No source changes are required to compile against 0.2.0. Review the points
below if your application matches one of them.

1. **`WithTimeout` now also applies when you pass your own `http.Client`.**
   Previously it was ignored with `WithHTTPClient`. Buffered calls made through
   a custom client now get the default 30 s per-attempt deadline. If you rely
   on longer buffered requests, set `WithTimeout(0)` to disable it or raise it.

2. **`Client.HTTPClient().Timeout` is now `0`** (it used to be 30 s). The
   deadline moved into the request context. If you reuse the returned
   `*http.Client` for your own requests and expected its timeout, set one
   yourself. With `WithTransport` or `WithHTTPClient`, streaming calls
   (`GetContentReader`, `GetPatchReader`, `DoStream`) no longer have a built-in
   bound on waiting for response headers, because `ResponseHeaderTimeout` is
   only set on the default transport: use a context deadline to bound them.

3. **`Projects.Create` and `Groups.Ensure` no longer surface HTTP 409.** Code
   that caught `gerrit.ErrConflict` from these two methods to detect a lost
   creation race will not see that error any more; `Create` returns the
   existing project and `Ensure` returns `nil`. All other methods still report
   409 as before.

4. **Group identifiers are normalised like other identifiers.** A group name
   passed already percent-encoded (for example `team%2Fapp`) was previously
   double-encoded and produced a 404; it now resolves correctly. Only a group
   whose name literally contains a `%XX` sequence would be addressed
   differently.

5. **Reported URLs are redacted.** `APIError.URL`, observer URLs, log lines and
   `url.Error.URL` never contain `access_token` (or `token` / `password` query
   values) any more. Tooling that extracted the token from those strings must
   not rely on it.

6. **Retries are rate limited.** Under 429/503 storms the effective retry rate
   is now capped by `WithRateLimit`, which can make a failing burst take longer
   to drain than before.

7. **Request bodies are encoded with `json.Marshal`** instead of
   `json.Encoder`, so the trailing newline is gone and `Content-Length` is one
   byte shorter. This is invisible to Gerrit.

## [0.1.0]

Initial release.

[0.2.0]: https://github.com/Rufics/go-gerrit/compare/v0.1.0...v0.2.0
[0.1.0]: https://github.com/Rufics/go-gerrit/releases/tag/v0.1.0
