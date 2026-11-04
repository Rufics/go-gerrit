// Package gerrit is a production-grade client for the Gerrit Code Review REST
// API (https://gerrit-review.googlesource.com/Documentation/rest-api.html).
//
// It is designed for high-load, zero-trust environments:
//
//   - context.Context on every call for cancellation and deadlines;
//   - authentication aligned with the Gerrit spec — HTTP Basic and the
//     access_token query parameter over the "/a/" namespace — resolved once at
//     construction (no per-request credential work). mTLS is supported at the
//     transport layer, and a custom Authenticator (e.g. an OAuth bearer token for
//     an SSO-fronted Gerrit) can be plugged via WithAuth;
//   - automatic retries with jittered exponential backoff, honouring
//     Retry-After and limited to idempotent requests by default;
//   - a client-side token-bucket rate limiter;
//   - a connection-pool-tuned, TLS 1.2+ transport;
//   - per-attempt deadlines (WithTimeout) that never cut a streaming download
//     short;
//   - low allocations: pooled response-read buffers, compact-JSON (pp=0)
//     requests, and streaming downloads for large files
//     (GetContentReader/GetPatchReader);
//   - credential redaction in logs, observer events and errors, including the
//     access_token query parameter;
//   - structured logging via log/slog and an Observer hook for metrics/tracing;
//   - bounded response reads and Gerrit's XSSI prefix handling.
//
// The library depends only on the Go standard library.
//
// # Getting started
//
//	c, err := gerrit.New("https://gerrit.example.com",
//	    gerrit.WithBasicAuth("svc-bot", os.Getenv("GERRIT_HTTP_TOKEN")),
//	    gerrit.WithRateLimit(20, 40),
//	    gerrit.WithLogger(slog.Default()),
//	)
//	if err != nil {
//	    return err
//	}
//	changes, err := c.Changes().QueryAll(ctx, "status:open owner:self", "CURRENT_REVISION")
//
// REST resources are reached through service accessors: Access, Accounts,
// Changes, Config, Groups, Plugins, Projects and Documentation.
//
// # Endpoints without a typed wrapper
//
// Plugin endpoints and APIs this package does not wrap go through the same
// pipeline (auth, rate limiting, retries, deadlines, redaction, error mapping)
// via Client.Do, Client.DoRaw and Client.DoStream with a Request:
//
//	var out map[string]any
//	err := c.Do(ctx, gerrit.Request{
//	    Method: http.MethodPost,
//	    Path:   "plugins/my-plugin/projects/" + gerrit.EncodeID("team/app") + "/refresh",
//	    Body:   map[string]bool{"force": true},
//	}, &out)
//
// # Concurrency
//
// A *Client is immutable after New and safe for concurrent use by any number
// of goroutines; the rate limiter admits waiters in arrival order, and no
// request state is shared between calls.
//
// # Errors
//
// HTTP failures are returned as *APIError, which also matches the package
// sentinel errors via errors.Is, e.g. errors.Is(err, gerrit.ErrNotFound) or the
// IsNotFound/IsConflict/IsForbidden helpers.
package gerrit
