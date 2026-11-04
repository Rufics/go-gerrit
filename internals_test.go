package gerrit

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"net"
	"net/http"
	"net/url"
	"strings"
	"sync/atomic"
	"syscall"
	"testing"
	"time"
)

type errReader struct{ err error }

func (r *errReader) Read([]byte) (int, error) { return 0, r.err }

// ── retry ─────────────────────────────────────────────────────────────────────

func TestRetryPolicy_MaxAttempts(t *testing.T) {
	if (RetryPolicy{MaxAttempts: 0}).maxAttempts() != 1 {
		t.Error("0 should clamp to 1")
	}
	if (RetryPolicy{MaxAttempts: 3}).maxAttempts() != 3 {
		t.Error("3 should stay 3")
	}
}

func TestRetryPolicy_Backoff(t *testing.T) {
	p := RetryPolicy{BaseDelay: 100 * time.Millisecond, MaxDelay: time.Second, RespectRetryAfter: true}
	if d := p.backoff(0, 200*time.Millisecond); d != 200*time.Millisecond {
		t.Errorf("retry-after within cap = %v", d)
	}
	if d := p.backoff(0, 5*time.Second); d != time.Second {
		t.Errorf("retry-after over cap should clamp to MaxDelay, got %v", d)
	}
	for i := 0; i < 8; i++ {
		if d := p.backoff(10, 0); d < 0 || d > time.Second {
			t.Fatalf("jittered backoff out of range: %v", d)
		}
	}
	// base <= 0 uses default base.
	if d := (RetryPolicy{}).backoff(0, 0); d < 0 {
		t.Errorf("default base backoff negative: %v", d)
	}
}

func TestRetryPolicy_StatusRetryable(t *testing.T) {
	if !(RetryPolicy{}).statusRetryable(503) {
		t.Error("503 should be retryable by default")
	}
	if (RetryPolicy{}).statusRetryable(200) {
		t.Error("200 should not be retryable")
	}
	if !(RetryPolicy{RetryableStatus: []int{418}}).statusRetryable(418) {
		t.Error("custom status not honoured")
	}
}

func TestMethodIsIdempotent(t *testing.T) {
	if !methodIsIdempotent(http.MethodGet) || !methodIsIdempotent(http.MethodPut) {
		t.Error("GET/PUT should be idempotent")
	}
	if methodIsIdempotent(http.MethodPost) {
		t.Error("POST should not be idempotent")
	}
}

func TestIsRetryableNetErr(t *testing.T) {
	if isRetryableNetErr(nil) {
		t.Error("nil")
	}
	if isRetryableNetErr(context.Canceled) {
		t.Error("context.Canceled should not be retryable")
	}
	if !isRetryableNetErr(&url.Error{Op: "Get", URL: "x", Err: timeoutErr{}}) {
		t.Error("url.Error wrapping a timeout should be retryable")
	}
	if !isRetryableNetErr(io.EOF) || !isRetryableNetErr(io.ErrUnexpectedEOF) {
		t.Error("EOF should be retryable")
	}
	if !isRetryableNetErr(syscall.ECONNRESET) || !isRetryableNetErr(syscall.ECONNREFUSED) {
		t.Error("conn reset/refused should be retryable")
	}
	if isRetryableNetErr(errors.New("nope")) {
		t.Error("generic error should not be retryable")
	}
}

func TestIsDialError(t *testing.T) {
	if !isDialError(&net.OpError{Op: "dial", Err: errors.New("x")}) {
		t.Error("dial OpError should be a dial error")
	}
	if isDialError(errors.New("x")) {
		t.Error("generic error is not a dial error")
	}
}

func TestParseRetryAfter_Negative(t *testing.T) {
	if d := parseRetryAfter("-5", time.Unix(1000, 0)); d != 0 {
		t.Errorf("negative seconds should be 0, got %v", d)
	}
	if d := parseRetryAfter("garbage", time.Unix(1000, 0)); d != 0 {
		t.Errorf("garbage should be 0, got %v", d)
	}
}

// ── rate limiter ──────────────────────────────────────────────────────────────

func TestRateLimiter_WaitSleepsThenSucceeds(t *testing.T) {
	rl := newRateLimiter(1000, 1)
	rl.reserve() // drain the single token
	if err := rl.Wait(context.Background()); err != nil {
		t.Fatalf("Wait = %v", err)
	}
}

func TestNewRateLimiter_BurstFloor(t *testing.T) {
	rl := newRateLimiter(10, 0)
	if rl == nil || rl.burst != 1 {
		t.Fatalf("burst floor not applied: %+v", rl)
	}
}

func TestSleepCtx_NonPositive(t *testing.T) {
	if err := sleepCtx(context.Background(), 0); err != nil {
		t.Errorf("sleepCtx(live, 0) = %v", err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if err := sleepCtx(ctx, 0); !errors.Is(err, context.Canceled) {
		t.Errorf("sleepCtx(cancelled, 0) = %v", err)
	}
}

// ── decode ────────────────────────────────────────────────────────────────────

func TestDecodeBase64Content(t *testing.T) {
	if b, err := decodeBase64Content([]byte("aGk=")); err != nil || string(b) != "hi" {
		t.Errorf("std base64: %q %v", b, err)
	}
	// "____" is valid URL-safe but invalid standard base64, exercising the fallback.
	if _, err := decodeBase64Content([]byte("____")); err != nil {
		t.Errorf("url-safe fallback failed: %v", err)
	}
	if _, err := decodeBase64Content([]byte("@@@@")); err == nil {
		t.Error("invalid base64 should error")
	}
}

func TestDecodeJSON(t *testing.T) {
	var v struct{ X int }
	if err := decodeJSON([]byte(`{"X":1}`), &v); err != nil || v.X != 1 {
		t.Errorf("decode: %v %+v", err, v)
	}
	if err := decodeJSON(nil, &v); err != nil {
		t.Errorf("nil body should be nil: %v", err)
	}
	if err := decodeJSON([]byte("   "), nil); err != nil {
		t.Errorf("empty + nil out should be nil: %v", err)
	}
	if err := decodeJSON([]byte("not json"), &v); err == nil {
		t.Error("invalid json should error")
	}
}

// ── encode ────────────────────────────────────────────────────────────────────

func TestItoa(t *testing.T) {
	if itoa(7) != "7" {
		t.Error("itoa")
	}
}

// ── observability ─────────────────────────────────────────────────────────────

func TestObserverFuncs(t *testing.T) {
	var req, resp, retry bool
	o := ObserverFuncs{
		Request:  func(RequestInfo) { req = true },
		Response: func(ResponseInfo) { resp = true },
		Retry:    func(RetryInfo) { retry = true },
	}
	o.OnRequest(RequestInfo{})
	o.OnResponse(ResponseInfo{})
	o.OnRetry(RetryInfo{})
	if !req || !resp || !retry {
		t.Error("ObserverFuncs did not dispatch")
	}
	// Nil fields must be safe.
	var z ObserverFuncs
	z.OnRequest(RequestInfo{})
	z.OnResponse(ResponseInfo{})
	z.OnRetry(RetryInfo{})
}

func TestRedactURL(t *testing.T) {
	// No '@': returned as-is without paying for a parse.
	if got := redactURL("https://h/a/x?pp=0"); got != "https://h/a/x?pp=0" {
		t.Errorf("no userinfo: got %q", got)
	}
	// Userinfo is redacted.
	if got := redactURL("https://user:pass@h/x"); got != "https://redacted@h/x" {
		t.Errorf("redact: got %q", got)
	}
	// '@' present but unparseable: returned unchanged.
	in := "https://user@%zz/x"
	if got := redactURL(in); got != in {
		t.Errorf("parse error: got %q", got)
	}
}

func TestDrainAndClose_DefaultLimit(t *testing.T) {
	drainAndClose(io.NopCloser(strings.NewReader("some body")), 0) // limit <= 0 → default
}

// ── error formatting ──────────────────────────────────────────────────────────

func TestAPIError_FormatVariants(t *testing.T) {
	if got := (&APIError{StatusCode: 500}).Error(); got != "gerrit: HTTP 500" {
		t.Errorf("no-status format: %q", got)
	}
	if got := (&APIError{StatusCode: 500, Status: "500 X", Message: "boom"}).Error(); got != "gerrit: 500 X: boom" {
		t.Errorf("message format: %q", got)
	}
	if errors.Is(&APIError{StatusCode: 404}, errors.New("unrelated")) {
		t.Error("unrelated target should not match")
	}
}

// ── transport internals ───────────────────────────────────────────────────────

func TestCallOptions(t *testing.T) {
	cc := &callConfig{}
	withIdempotent()(cc)
	withAccept("text/plain")(cc)
	withContentType("application/xml")(cc)
	withHeader("X", "1")(cc)
	withHeader("X", "2")(cc)
	if !cc.idempotent || cc.accept != "text/plain" || cc.contentType != "application/xml" || len(cc.header["X"]) != 2 {
		t.Errorf("callConfig = %+v", cc)
	}
}

func TestDo_MarshalError(t *testing.T) {
	c, _ := mockServer(t, mockResponse{})
	if err := c.callJSON(context.Background(), http.MethodPost, "p", nil, make(chan int), nil); err == nil {
		t.Fatal("expected marshal error")
	}
}

func TestNew_RejectsInvalidStaticAuth(t *testing.T) {
	if _, err := New("http://h", WithAuth(BasicAuth{})); err == nil {
		t.Error("empty basic username should fail at construction")
	}
	if _, err := New("http://h", WithAccessToken("")); err == nil {
		t.Error("empty access token should fail at construction")
	}
}

// failingAuth is a custom (dynamic) Authenticator whose Apply always errors.
type failingAuth struct{}

func (failingAuth) Apply(*http.Request) error { return errors.New("auth boom") }
func (failingAuth) NeedsAuthPrefix() bool     { return true }

func TestRoundtrip_DynamicAuthError(t *testing.T) {
	c, err := New("http://h", WithAuth(failingAuth{}), WithRetry(RetryPolicy{MaxAttempts: 1}))
	if err != nil {
		t.Fatal(err)
	}
	if _, e := c.Projects().Get(context.Background(), "p"); e == nil || !strings.Contains(e.Error(), "auth boom") {
		t.Fatalf("expected dynamic auth error, got %v", e)
	}
}

func TestDoRaw_BuildRequestError(t *testing.T) {
	c, _ := New("http://h", WithRetry(RetryPolicy{MaxAttempts: 1}))
	if _, _, _, err := c.callBytes(context.Background(), "BAD METHOD", "p", nil, nil, &callConfig{}); err == nil {
		t.Fatal("expected build-request error")
	}
}

func TestDoRaw_ReadBodyError(t *testing.T) {
	tr := &funcTransport{fn: func(*http.Request) (*http.Response, error) {
		return &http.Response{
			StatusCode: 200,
			Header:     make(http.Header),
			Body:       io.NopCloser(&errReader{err: errors.New("read fail")}),
		}, nil
	}}
	c, _ := New("http://h", WithTransport(tr), WithRetry(RetryPolicy{MaxAttempts: 1}))
	if _, _, _, err := c.callBytes(context.Background(), http.MethodGet, "p", nil, nil, &callConfig{}); err == nil {
		t.Fatal("expected read-body error")
	}
}

func TestSetHeaders_AcceptAndCustomHeader(t *testing.T) {
	c, req := mockServer(t, mockResponse{})
	cc := &callConfig{accept: "text/plain", header: http.Header{"X-Custom": {"v"}}}
	if _, _, _, err := c.callBytes(context.Background(), http.MethodGet, "p", nil, nil, cc); err != nil {
		t.Fatal(err)
	}
	if req.Header.Get("Accept") != "text/plain" || req.Header.Get("X-Custom") != "v" {
		t.Errorf("accept=%q custom=%q", req.Header.Get("Accept"), req.Header.Get("X-Custom"))
	}
}

func TestSetHeaders_EmptyRequestID(t *testing.T) {
	c, req := mockServer(t, mockResponse{}, WithRequestIDFunc(func() string { return "" }))
	if _, err := c.Projects().Get(context.Background(), "p"); err != nil {
		t.Fatal(err)
	}
	if len(req.Header.Values("X-Request-Id")) != 0 {
		t.Error("empty request id should not set the header")
	}
}

func TestNewAPIError_TruncationAndRequestID(t *testing.T) {
	big := strings.Repeat("x", 5000)
	c, _ := mockServer(t, mockResponse{
		Status: http.StatusBadRequest,
		Header: map[string]string{"X-Request-Id": "rid-7"},
		Body:   big,
	})
	_, err := c.Projects().Get(context.Background(), "p")
	apiErr, ok := AsAPIError(err)
	if !ok {
		t.Fatalf("not an APIError: %v", err)
	}
	if len(apiErr.Body) <= 4096 {
		t.Errorf("body not truncated: %d", len(apiErr.Body))
	}
	if apiErr.RequestID != "rid-7" {
		t.Errorf("request id = %q", apiErr.RequestID)
	}
}

func TestFilterHeaders(t *testing.T) {
	if filterHeaders(nil) != nil {
		t.Error("nil header → nil")
	}
	if filterHeaders(http.Header{"X-Bogus": {"v"}}) != nil {
		t.Error("no allowlisted header → nil")
	}
	out := filterHeaders(http.Header{"Content-Type": {"application/json"}, "X-Bogus": {"v"}})
	if out.Get("Content-Type") != "application/json" || out.Get("X-Bogus") != "" {
		t.Errorf("filterHeaders kept wrong set: %v", out)
	}
}

func TestFirstHeader(t *testing.T) {
	h := http.Header{"B": {"2"}}
	if firstHeader(h, "A", "B") != "2" {
		t.Error("should find B")
	}
	if firstHeader(h, "Z") != "" {
		t.Error("missing key → empty")
	}
}

func TestLogging(t *testing.T) {
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))

	var n int32
	tr := &funcTransport{fn: func(*http.Request) (*http.Response, error) {
		if atomic.AddInt32(&n, 1) < 2 {
			return makeResp(503, ""), nil
		}
		return makeResp(200, gerritJSON(`{}`)), nil
	}}
	c, _ := New("http://h", WithTransport(tr), WithLogger(logger), WithRetry(fastRetry(503)))
	if _, err := c.Projects().Get(context.Background(), "p"); err != nil {
		t.Fatal(err)
	}

	var m int32
	tr2 := &funcTransport{fn: func(*http.Request) (*http.Response, error) {
		if atomic.AddInt32(&m, 1) < 2 {
			return nil, timeoutErr{}
		}
		return makeResp(200, gerritJSON(`{}`)), nil
	}}
	c2, _ := New("http://h", WithTransport(tr2), WithLogger(logger), WithRetry(fastRetry(503)))
	if _, err := c2.Projects().Get(context.Background(), "p"); err != nil {
		t.Fatal(err)
	}
}

func TestDoRaw_NilCallConfig(t *testing.T) {
	c, _ := mockServer(t, mockResponse{})
	if _, _, _, err := c.callBytes(context.Background(), http.MethodGet, "p", nil, nil, nil); err != nil {
		t.Fatal(err)
	}
}

func TestDo_AppliesCallOptions(t *testing.T) {
	c, req := mockServer(t, mockResponse{})
	var out map[string]any
	if err := c.callJSON(context.Background(), http.MethodGet, "p", nil, nil, &out, withAccept("text/plain")); err != nil {
		t.Fatal(err)
	}
	if req.Header.Get("Accept") != "text/plain" {
		t.Errorf("accept = %q", req.Header.Get("Accept"))
	}
}

func TestDoRaw_NetworkRetryContextCancelled(t *testing.T) {
	tr := &funcTransport{fn: func(*http.Request) (*http.Response, error) { return nil, timeoutErr{} }}
	c, _ := New("http://h", WithTransport(tr),
		WithRetry(RetryPolicy{MaxAttempts: 5, BaseDelay: time.Second, MaxDelay: time.Second, RetryableStatus: []int{503}}))
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Millisecond)
	defer cancel()
	if _, err := c.Projects().Get(ctx, "p"); !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("expected DeadlineExceeded, got %v", err)
	}
}

func TestRequestBody_GetBodyOnRedirect(t *testing.T) {
	// A 307 redirect on a request with a body makes net/http call req.GetBody to
	// replay the buffered body against the new location.
	var hits int32
	c, _ := mockServerFunc(t, func(r *http.Request) mockResponse {
		if atomic.AddInt32(&hits, 1) == 1 {
			return mockResponse{Status: http.StatusTemporaryRedirect, Header: map[string]string{"Location": "/v2/desc"}}
		}
		return mockResponse{JSON: `"d"`}
	})
	if _, err := c.Projects().SetDescription(context.Background(), "p", "d", "msg"); err != nil {
		t.Fatal(err)
	}
	if atomic.LoadInt32(&hits) < 2 {
		t.Fatalf("redirect not followed; hits=%d", hits)
	}
}

func TestDoRaw_RateLimiterWaitCancelled(t *testing.T) {
	c, _ := mockServer(t, mockResponse{}, WithRateLimit(0.5, 1)) // 0.5/s, burst 1
	// First request consumes the single burst token.
	if _, err := c.Projects().Get(context.Background(), "p"); err != nil {
		t.Fatal(err)
	}
	// Second request must wait ~2s for a token; cancel it first.
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Millisecond)
	defer cancel()
	if _, err := c.Projects().Get(ctx, "p"); !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("expected DeadlineExceeded from limiter, got %v", err)
	}
}

func TestReadInto(t *testing.T) {
	read := func(cl int64, limit int64, body string) (string, error) {
		resp := &http.Response{ContentLength: cl, Body: io.NopCloser(strings.NewReader(body))}
		buf := getBuf()
		defer putBuf(buf)
		err := readInto(resp, limit, buf)
		return buf.String(), err
	}

	// limit <= 0 falls back to the default; unknown length (chunked).
	if got, err := read(-1, 0, "hi"); err != nil || got != "hi" {
		t.Fatalf("default limit: got %q err %v", got, err)
	}
	// Content-Length present and within limit pre-grows the buffer.
	if got, err := read(5, 100, "hello"); err != nil || got != "hello" {
		t.Fatalf("content-length: got %q err %v", got, err)
	}
	// Over the limit errors.
	if _, err := read(-1, 3, "toolong"); err == nil {
		t.Fatal("expected over-limit error")
	}
}

func TestPutBuf_SizeGuard(t *testing.T) {
	big := getBuf()
	big.Grow(maxPooledBuf + 1)
	putBuf(big) // dropped (too large) — must not panic
	putBuf(nil) // nil — must not panic
	small := getBuf()
	small.WriteString("x")
	putBuf(small) // retained
}

func TestRateLimiter_WaitInterruptedDuringSleep(t *testing.T) {
	rl := newRateLimiter(1, 1) // 1/s; the next token is ~1s away
	rl.reserve()               // drain the burst
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Millisecond)
	defer cancel()
	if err := rl.Wait(ctx); !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("expected DeadlineExceeded, got %v", err)
	}
}
