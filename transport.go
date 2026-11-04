package gerrit

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/tls"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

const defaultMaxResponseBytes int64 = 64 << 20 // 64 MiB

// maxDrainBytes bounds how much of an unwanted body (a retried 503, for
// example) is read before the connection is closed. Reading a small prefix
// keeps a keep-alive connection reusable; anything larger is cheaper to drop.
const maxDrainBytes int64 = 256 << 10

var defaultUserAgent = "go-gerrit/" + Version

// defaultHTTPTransport returns a connection-pool-tuned transport suitable for
// talking to a single Gerrit host under load. responseHeaderTimeout bounds the
// wait for response headers so a stalled server cannot pin a goroutine
// forever even on streaming calls, which carry no per-attempt deadline.
func defaultHTTPTransport(tlsCfg *tls.Config, responseHeaderTimeout time.Duration) *http.Transport {
	return &http.Transport{
		Proxy: http.ProxyFromEnvironment,
		DialContext: (&net.Dialer{
			Timeout:   10 * time.Second,
			KeepAlive: 30 * time.Second,
		}).DialContext,
		ForceAttemptHTTP2:     true,
		MaxIdleConns:          100,
		MaxIdleConnsPerHost:   100,
		MaxConnsPerHost:       0,
		IdleConnTimeout:       90 * time.Second,
		TLSHandshakeTimeout:   10 * time.Second,
		ResponseHeaderTimeout: responseHeaderTimeout,
		ExpectContinueTimeout: 1 * time.Second,
		TLSClientConfig:       tlsCfg,
	}
}

// randRead is the source of randomness for request ids; overridable in tests.
var randRead = rand.Read

// defaultRequestID generates a random 128-bit hex correlation id.
func defaultRequestID() string {
	var b [16]byte
	if _, err := randRead(b[:]); err != nil {
		return strconv.FormatInt(time.Now().UnixNano(), 16)
	}
	return hex.EncodeToString(b[:])
}

// callConfig holds per-call overrides set through callOptions.
type callConfig struct {
	idempotent  bool
	stream      bool // response body is handed to the caller: no attempt deadline on it
	accept      string
	contentType string
	header      http.Header
}

type callOption func(*callConfig)

// withIdempotent marks a non-idempotent method (POST) as safe to retry. Use
// only when the endpoint tolerates duplicate delivery.
func withIdempotent() callOption {
	return func(c *callConfig) { c.idempotent = true }
}

// withAccept overrides the Accept header.
func withAccept(v string) callOption {
	return func(c *callConfig) { c.accept = v }
}

// withContentType overrides the request Content-Type.
func withContentType(v string) callOption {
	return func(c *callConfig) { c.contentType = v }
}

// withHeader adds an extra request header.
func withHeader(k, v string) callOption {
	return func(c *callConfig) {
		if c.header == nil {
			c.header = http.Header{}
		}
		c.header.Add(k, v)
	}
}

// marshalBody JSON-encodes a request body into a slice owned by the request.
//
// The slice deliberately does not come from bufPool: net/http may still be
// writing the body (in the transport's write goroutine) after Do returns,
// e.g. when the server answers before consuming the request, and GetBody
// replays it on redirects. Recycling that memory would race with the writer.
func marshalBody(body any) ([]byte, error) {
	b, err := json.Marshal(body)
	if err != nil {
		return nil, fmt.Errorf("gerrit: marshal request body: %w", err)
	}
	return b, nil
}

// callJSON performs a JSON request: body (if non-nil) is marshalled, and the
// response (if out is non-nil) is decoded from a pooled read buffer that is
// recycled afterwards.
func (c *Client) callJSON(ctx context.Context, method, path string, query url.Values, body, out any, opts ...callOption) error {
	cc := &callConfig{}
	for _, o := range opts {
		o(cc)
	}

	var bodyBytes []byte
	if body != nil {
		b, err := marshalBody(body)
		if err != nil {
			return err
		}
		bodyBytes = b
	}

	resp, err := c.roundtrip(ctx, method, path, query, bodyBytes, cc)
	if err != nil {
		return err
	}
	defer func() { _ = resp.Body.Close() }()

	rbuf := getBuf()
	defer putBuf(rbuf)
	if err := readInto(resp, c.maxRespBytes, rbuf); err != nil {
		return fmt.Errorf("gerrit: %s %s: read body: %w", method, path, err)
	}
	// json.Unmarshal copies what it needs into out, so the buffer is safe to
	// recycle once decode returns.
	return decodeJSON(stripXSSI(rbuf.Bytes()), out)
}

// JSON verb helpers used by the resource services.

func (c *Client) get(ctx context.Context, path string, query url.Values, out any, opts ...callOption) error {
	return c.callJSON(ctx, http.MethodGet, path, query, nil, out, opts...)
}

func (c *Client) post(ctx context.Context, path string, body, out any, opts ...callOption) error {
	return c.callJSON(ctx, http.MethodPost, path, nil, body, out, opts...)
}

func (c *Client) put(ctx context.Context, path string, body, out any, opts ...callOption) error {
	return c.callJSON(ctx, http.MethodPut, path, nil, body, out, opts...)
}

func (c *Client) delete(ctx context.Context, path string, out any, opts ...callOption) error {
	return c.callJSON(ctx, http.MethodDelete, path, nil, nil, out, opts...)
}

// postRaw POSTs a raw (non-JSON) body, such as an SSH public key, with the
// given content type, and decodes a JSON response into out.
func (c *Client) postRaw(ctx context.Context, path string, body []byte, contentType string, out any) error {
	raw, _, _, err := c.callBytes(ctx, http.MethodPost, path, nil, body, &callConfig{contentType: contentType})
	if err != nil {
		return err
	}
	return decodeJSON(raw, out)
}

// putRaw PUTs a raw (non-JSON) body, such as file content in a change edit,
// with the given content type. A nil out skips response decoding.
func (c *Client) putRaw(ctx context.Context, path string, body []byte, contentType string, out any) error {
	raw, _, _, err := c.callBytes(ctx, http.MethodPut, path, nil, body, &callConfig{contentType: contentType})
	if err != nil {
		return err
	}
	return decodeJSON(raw, out)
}

// getContent returns base64-decoded content from Gerrit's file/commit content
// endpoints. Use the streaming GetContentReader for large files.
func (c *Client) getContent(ctx context.Context, path string, query url.Values) ([]byte, error) {
	raw, _, _, err := c.callBytes(ctx, http.MethodGet, path, query, nil, &callConfig{})
	if err != nil {
		return nil, err
	}
	return decodeBase64Content(raw)
}

// callBytes runs the pipeline and returns a copy of the XSSI-stripped body. The
// copy is required because these bytes escape to callers (e.g. GetPatch) while
// the read buffer is recycled.
func (c *Client) callBytes(ctx context.Context, method, path string, query url.Values, bodyBytes []byte, cc *callConfig) ([]byte, http.Header, int, error) {
	resp, err := c.roundtrip(ctx, method, path, query, bodyBytes, cc)
	if err != nil {
		return nil, nil, 0, err
	}
	defer func() { _ = resp.Body.Close() }()

	rbuf := getBuf()
	defer putBuf(rbuf)
	if err := readInto(resp, c.maxRespBytes, rbuf); err != nil {
		return nil, resp.Header, resp.StatusCode, fmt.Errorf("gerrit: %s %s: read body: %w", method, path, err)
	}
	stripped := stripXSSI(rbuf.Bytes())
	out := make([]byte, len(stripped))
	copy(out, stripped)
	return out, resp.Header, resp.StatusCode, nil
}

// callStream runs the pipeline and hands back the open response for the caller
// to read and close, without buffering the payload. The attempt deadline covers
// only the exchange up to the response headers; reading the body is governed by
// ctx alone.
func (c *Client) callStream(ctx context.Context, method, path string, query url.Values, bodyBytes []byte, cc *callConfig) (*http.Response, error) {
	if cc == nil {
		cc = &callConfig{}
	}
	cc.stream = true
	return c.roundtrip(ctx, method, path, query, bodyBytes, cc)
}

// cancelOnClose ties a per-attempt context to the response body: the deadline
// keeps covering the body read and is released as soon as the body is closed.
type cancelOnClose struct {
	io.ReadCloser
	cancel context.CancelFunc
}

func (b *cancelOnClose) Close() error {
	err := b.ReadCloser.Close()
	b.cancel()
	return err
}

// roundtrip is the shared request pipeline: rate limiting, retries with jittered
// backoff, per-attempt deadlines, credential application, observer/log events
// and error mapping. On success it returns the response with its body still
// open (the caller reads and closes it). On an HTTP error it reads the body,
// builds an *APIError and closes.
func (c *Client) roundtrip(ctx context.Context, method, path string, query url.Values, bodyBytes []byte, cc *callConfig) (*http.Response, error) {
	if cc == nil {
		cc = &callConfig{}
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	// fullURL carries the access_token (when configured); redacted never does
	// and is the only form that reaches logs, observers and errors.
	fullURL, redacted := c.resolveURL(path, query)

	policy := c.retry
	maxAttempts := policy.maxAttempts()
	canRetry := methodIsIdempotent(method) || cc.idempotent
	reqID := ""
	if c.requestID != nil {
		reqID = c.requestID()
	}

	for attempt := 1; ; attempt++ {
		// Every attempt (not just the first) is admitted by the limiter, so a
		// retry storm after 429/503 stays within the configured rate.
		if err := c.limiter.Wait(ctx); err != nil {
			return nil, err
		}

		attemptCtx, cancel := c.attemptContext(ctx, cc)

		var bodyReader io.Reader
		if bodyBytes != nil {
			bodyReader = bytes.NewReader(bodyBytes)
		}
		req, err := http.NewRequestWithContext(attemptCtx, method, fullURL, bodyReader)
		if err != nil {
			cancel()
			return nil, fmt.Errorf("gerrit: build request: %w", err)
		}
		if bodyBytes != nil {
			b := bodyBytes
			req.ContentLength = int64(len(b))
			req.GetBody = func() (io.ReadCloser, error) {
				return io.NopCloser(bytes.NewReader(b)), nil
			}
		}
		c.setHeaders(req, cc, reqID, bodyBytes != nil)
		if err := c.applyAuth(req); err != nil {
			cancel()
			return nil, err
		}

		c.observer.OnRequest(RequestInfo{Method: method, URL: redacted, Attempt: attempt})
		c.logDebug("gerrit request", method, redacted, attempt, 0, 0)

		start := time.Now()
		resp, err := c.httpClient.Do(req)
		dur := time.Since(start)

		if err != nil {
			cancel()
			err = sanitizeTransportErr(err, redacted)
			c.observer.OnResponse(ResponseInfo{Method: method, URL: redacted, Attempt: attempt, Duration: dur, Err: err})
			// An attempt that hit its own deadline while the caller's context is
			// still live is a transient failure; the caller's cancellation is not.
			attemptTimedOut := attemptCtx.Err() != nil && ctx.Err() == nil
			retryable := (isRetryableNetErr(err) || attemptTimedOut) && (canRetry || isDialError(err))
			if attempt < maxAttempts && retryable {
				delay := policy.backoff(attempt-1, 0)
				c.observer.OnRetry(RetryInfo{Method: method, URL: redacted, Attempt: attempt, Delay: delay, Err: err})
				c.logRetry(method, redacted, attempt, 0, delay, err)
				if werr := sleepCtx(ctx, delay); werr != nil {
					return nil, werr
				}
				continue
			}
			return nil, fmt.Errorf("gerrit: %s %s: %w", method, redacted, err)
		}

		status := resp.StatusCode
		if policy.statusRetryable(status) && attempt < maxAttempts && canRetry {
			var ra time.Duration
			if policy.RespectRetryAfter {
				ra = parseRetryAfter(resp.Header.Get("Retry-After"), time.Now())
			}
			delay := policy.backoff(attempt-1, ra)
			c.observer.OnResponse(ResponseInfo{Method: method, URL: redacted, Attempt: attempt, StatusCode: status, Duration: dur})
			c.observer.OnRetry(RetryInfo{Method: method, URL: redacted, Attempt: attempt, StatusCode: status, Delay: delay})
			c.logRetry(method, redacted, attempt, status, delay, nil)
			drainAndClose(resp.Body, maxDrainBytes)
			cancel()
			if werr := sleepCtx(ctx, delay); werr != nil {
				return nil, werr
			}
			continue
		}

		c.observer.OnResponse(ResponseInfo{Method: method, URL: redacted, Attempt: attempt, StatusCode: status, Duration: dur})
		c.logDebug("gerrit response", method, redacted, attempt, status, dur)

		if status >= 400 {
			apiErr := c.readAPIError(method, redacted, resp, reqID)
			cancel()
			return nil, apiErr
		}
		resp.Body = &cancelOnClose{ReadCloser: resp.Body, cancel: cancel}
		return resp, nil
	}
}

// attemptContext derives the context for one attempt. Buffered calls get the
// configured per-attempt timeout (covering headers and body); streaming calls
// do not, because the body is read by the caller at its own pace and the
// transport's ResponseHeaderTimeout already bounds the wait for headers.
func (c *Client) attemptContext(ctx context.Context, cc *callConfig) (context.Context, context.CancelFunc) {
	if c.timeout <= 0 || cc.stream {
		return ctx, func() {}
	}
	return context.WithTimeout(ctx, c.timeout)
}

// sanitizeTransportErr rewrites the URL that net/http embeds in *url.Error so a
// query-borne credential (access_token, or one added by a custom Authenticator)
// never surfaces through err.Error(). The *url.Error is freshly allocated per
// call by net/http, so mutating it is safe.
func sanitizeTransportErr(err error, redacted string) error {
	var ue *url.Error
	if errors.As(err, &ue) {
		ue.URL = redacted
	}
	return err
}

// applyAuth attaches the precomputed credential (or invokes a custom
// Authenticator). Static schemes resolved at New time add no per-request work
// beyond a single header set; token auth rides in the URL.
func (c *Client) applyAuth(req *http.Request) error {
	switch {
	case c.authHeader != "":
		req.Header.Set("Authorization", c.authHeader)
	case c.authDynamic:
		return c.auth.Apply(req)
	}
	return nil
}

func (c *Client) setHeaders(req *http.Request, cc *callConfig, reqID string, hasBody bool) {
	if c.userAgent != "" {
		req.Header.Set("User-Agent", c.userAgent)
	}
	accept := cc.accept
	if accept == "" {
		accept = "application/json"
	}
	req.Header.Set("Accept", accept)
	if hasBody {
		ct := cc.contentType
		if ct == "" {
			ct = "application/json"
		}
		req.Header.Set("Content-Type", ct)
	}
	if reqID != "" {
		req.Header.Set("X-Request-Id", reqID)
	}
	for k, vs := range cc.header {
		for _, v := range vs {
			req.Header.Add(k, v)
		}
	}
}

// readInto reads at most limit bytes of the response body into buf, pre-sizing
// from Content-Length when known. It does not close the body (the caller does).
func readInto(resp *http.Response, limit int64, buf *bytes.Buffer) error {
	if limit <= 0 {
		limit = defaultMaxResponseBytes
	}
	if n := resp.ContentLength; n > 0 && n <= limit {
		buf.Grow(int(n))
	}
	n, err := buf.ReadFrom(io.LimitReader(resp.Body, limit+1))
	if err != nil {
		return err
	}
	if n > limit {
		return fmt.Errorf("response exceeds %d bytes", limit)
	}
	return nil
}

// drainAndClose discards a bounded prefix of the body so the keep-alive
// connection can be reused, then closes it.
func drainAndClose(body io.ReadCloser, limit int64) {
	if limit <= 0 {
		limit = maxDrainBytes
	}
	_, _ = io.Copy(io.Discard, io.LimitReader(body, limit))
	_ = body.Close()
}

// readAPIError reads the (bounded) error body via a pooled buffer and builds the
// *APIError, then closes the body.
func (c *Client) readAPIError(method, redactedURL string, resp *http.Response, reqID string) *APIError {
	defer func() { _ = resp.Body.Close() }()

	buf := getBuf()
	defer putBuf(buf)
	_ = readInto(resp, c.maxRespBytes, buf) // best effort; an unreadable error body still yields a useful APIError

	raw := strings.TrimSpace(string(stripXSSI(buf.Bytes())))
	const maxBody = 4096
	stored := raw
	if len(stored) > maxBody {
		stored = stored[:maxBody] + "…(truncated)"
	}
	rid := reqID
	if v := firstHeader(resp.Header, "X-Request-Id", "X-Gerrit-Request-Id"); v != "" {
		rid = v
	}
	return &APIError{
		Method:     method,
		URL:        redactedURL,
		StatusCode: resp.StatusCode,
		Status:     resp.Status,
		Body:       stored,
		RequestID:  rid,
		Header:     redactHeaders(filterHeaders(resp.Header)),
	}
}

// filterHeaders keeps a small allowlist of diagnostically useful response
// headers so APIError stays compact.
func filterHeaders(h http.Header) http.Header {
	if len(h) == 0 {
		return nil
	}
	keep := []string{"Content-Type", "X-Request-Id", "X-Gerrit-Request-Id", "Retry-After", "Date"}
	out := http.Header{}
	for _, k := range keep {
		if v := h.Values(k); len(v) > 0 {
			out[http.CanonicalHeaderKey(k)] = append([]string(nil), v...)
		}
	}
	if len(out) == 0 {
		return nil
	}
	return out
}

func firstHeader(h http.Header, keys ...string) string {
	for _, k := range keys {
		if v := h.Get(k); v != "" {
			return v
		}
	}
	return ""
}

func (c *Client) logDebug(msg, method, urlStr string, attempt, status int, dur time.Duration) {
	if c.logger == nil {
		return
	}
	attrs := []any{"method", method, "url", urlStr, "attempt", attempt}
	if status != 0 {
		attrs = append(attrs, "status", status)
	}
	if dur != 0 {
		attrs = append(attrs, "duration", dur.String())
	}
	c.logger.Debug(msg, attrs...)
}

func (c *Client) logRetry(method, urlStr string, attempt, status int, delay time.Duration, err error) {
	if c.logger == nil {
		return
	}
	attrs := []any{"method", method, "url", urlStr, "attempt", attempt, "delay", delay.String()}
	if status != 0 {
		attrs = append(attrs, "status", status)
	}
	if err != nil {
		attrs = append(attrs, "error", err.Error())
	}
	c.logger.Warn("gerrit retry", attrs...)
}
