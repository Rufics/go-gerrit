package gerrit

import (
	"bytes"
	"context"
	"encoding/base64"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

// ── credential redaction ──────────────────────────────────────────────────────

func TestRedactURL_MasksQueryCredentials(t *testing.T) {
	cases := map[string]string{
		"https://h/a/x?pp=0&access_token=SECRET":   "https://h/a/x?pp=0&access_token=REDACTED",
		"https://h/a/x?access_token=SECRET&pp=0":   "https://h/a/x?access_token=REDACTED&pp=0",
		"https://h/a/x?recursive&access_token=S":   "https://h/a/x?recursive&access_token=REDACTED",
		"https://u:p@h/x?token=T&password=P":       "https://redacted@h/x?token=REDACTED&password=REDACTED",
		"https://h/x?q=status:open&n=5&recursive":  "https://h/x?q=status:open&n=5&recursive",
		"https://h/x?q=access_tokens+are+not+keys": "https://h/x?q=access_tokens+are+not+keys",
		"https://h/x?access_token=%zz&pp=0":        "https://h/x?access_token=REDACTED&pp=0",
	}
	for in, want := range cases {
		if got := redactURL(in); got != want {
			t.Errorf("redactURL(%q)\n got %q\nwant %q", in, got, want)
		}
	}
}

func TestAccessToken_NeverLeaks(t *testing.T) {
	const token = "SECRET-TOKEN"
	var logBuf bytes.Buffer
	logger := slog.New(slog.NewTextHandler(&logBuf, &slog.HandlerOptions{Level: slog.LevelDebug}))
	var mu sync.Mutex
	var seen []string
	obs := ObserverFuncs{
		Request:  func(i RequestInfo) { mu.Lock(); seen = append(seen, i.URL); mu.Unlock() },
		Response: func(i ResponseInfo) { mu.Lock(); seen = append(seen, i.URL); mu.Unlock() },
		Retry:    func(i RetryInfo) { mu.Lock(); seen = append(seen, i.URL); mu.Unlock() },
	}

	// HTTP error path: APIError, logs and observer.
	c, req := mockServer(t, mockResponse{Status: 404, Body: "nope"},
		WithAccessToken(token), WithLogger(logger), WithObserver(obs))
	_, err := c.Changes().Get(context.Background(), "1")
	if !IsNotFound(err) {
		t.Fatalf("expected 404, got %v", err)
	}
	if req.Query.Get("access_token") != token {
		t.Fatal("token must still reach the server")
	}
	apiErr, _ := AsAPIError(err)
	if strings.Contains(apiErr.URL, "access_token") || strings.Contains(err.Error(), token) {
		t.Errorf("token leaked into APIError: %v", err)
	}
	if strings.Contains(logBuf.String(), token) {
		t.Errorf("token leaked into logs: %s", logBuf.String())
	}

	// Transport error path: *url.Error embeds the request URL.
	logBuf.Reset()
	c2, err := New("http://127.0.0.1:1", WithAccessToken(token), WithLogger(logger), WithObserver(obs),
		WithRetry(RetryPolicy{MaxAttempts: 2, BaseDelay: time.Millisecond, MaxDelay: time.Millisecond}))
	if err != nil {
		t.Fatal(err)
	}
	_, err = c2.Changes().Get(context.Background(), "1")
	if err == nil {
		t.Fatal("expected a transport error")
	}
	var ue *url.Error
	if !errors.As(err, &ue) {
		t.Fatalf("expected *url.Error in chain, got %T", err)
	}
	if strings.Contains(err.Error(), token) || strings.Contains(ue.URL, token) {
		t.Errorf("token leaked into transport error: %v", err)
	}
	if strings.Contains(logBuf.String(), token) {
		t.Errorf("token leaked into retry logs: %s", logBuf.String())
	}

	mu.Lock()
	defer mu.Unlock()
	if len(seen) == 0 {
		t.Fatal("observer saw no events")
	}
	for _, u := range seen {
		if strings.Contains(u, token) {
			t.Errorf("token leaked into observer: %s", u)
		}
	}
}

func TestSanitizeTransportErr_NonURLError(t *testing.T) {
	plain := errors.New("plain")
	if got := sanitizeTransportErr(plain, "u"); got != plain {
		t.Errorf("non-url.Error must pass through, got %v", got)
	}
}

// ── request body ownership ────────────────────────────────────────────────────

// TestRequestBody_NotRecycledWhileInFlight regresses a data race: the server
// answers before consuming the request body, so net/http's write goroutine is
// still reading it when the call returns. The body must therefore be owned by
// the request, never by a pooled buffer. Run with -race.
func TestRequestBody_NotRecycledWhileInFlight(t *testing.T) {
	srv := makeServer(t, func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusBadRequest) // respond without reading r.Body
		writeBody(t, w, "bad")
	})
	c := newClient(t, srv)
	big := strings.Repeat("x", 256<<10) // larger than socket buffers: the write is still in flight
	var wg sync.WaitGroup
	for i := 0; i < 16; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := 0; j < 10; j++ {
				err := c.post(context.Background(), "changes/", map[string]string{"m": big}, nil)
				if !errors.Is(err, ErrBadRequest) {
					t.Errorf("expected 400, got %v", err)
					return
				}
			}
		}()
	}
	wg.Wait()
}

// ── rate limiter ──────────────────────────────────────────────────────────────

func TestRateLimiter_ReservesDistinctSlots(t *testing.T) {
	rl := newRateLimiter(10, 1) // 100ms per token, burst 1
	now := time.Unix(1000, 0)
	rl.nowFn = func() time.Time { return now }
	rl.last = now
	// Burst token, then each further caller is queued one slot later than the
	// previous one rather than all being told the same wait.
	waits := []time.Duration{rl.reserve(), rl.reserve(), rl.reserve(), rl.reserve()}
	want := []time.Duration{0, 100 * time.Millisecond, 200 * time.Millisecond, 300 * time.Millisecond}
	for i := range want {
		if d := waits[i] - want[i]; d < -time.Microsecond || d > time.Microsecond {
			t.Errorf("reserve #%d = %v, want %v", i, waits[i], want[i])
		}
	}
	// Time passes: the debt is repaid and the bucket refills up to burst.
	now = now.Add(time.Second)
	if d := rl.reserve(); d != 0 {
		t.Errorf("after refill reserve = %v, want 0", d)
	}
}

func TestRateLimiter_RefundOnCancel(t *testing.T) {
	rl := newRateLimiter(1, 1) // 1/s
	now := time.Unix(1000, 0)
	rl.nowFn = func() time.Time { return now }
	rl.last = now
	rl.sleepFn = func(ctx context.Context, d time.Duration) error { return context.Canceled }

	rl.reserve() // burst token gone
	if err := rl.Wait(context.Background()); !errors.Is(err, context.Canceled) {
		t.Fatalf("Wait = %v, want Canceled", err)
	}
	// The cancelled waiter's token was returned: the next caller is queued for
	// one slot, not two.
	if d := rl.reserve(); d != time.Second {
		t.Errorf("after refund reserve = %v, want 1s", d)
	}
	// Refund never overflows the bucket.
	now = now.Add(time.Hour)
	rl.refund()
	if rl.tokens != rl.burst {
		t.Errorf("tokens = %v, want burst %v", rl.tokens, rl.burst)
	}
}

func TestRateLimiter_ConcurrentWaitersAllAdmitted(t *testing.T) {
	rl := newRateLimiter(2000, 1)
	const n = 64
	var wg sync.WaitGroup
	var admitted int32
	for i := 0; i < n; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if err := rl.Wait(context.Background()); err == nil {
				atomic.AddInt32(&admitted, 1)
			}
		}()
	}
	wg.Wait()
	if admitted != n {
		t.Fatalf("admitted %d of %d", admitted, n)
	}
}

func TestRetry_EachAttemptIsRateLimited(t *testing.T) {
	var n int32
	tr := &funcTransport{fn: func(*http.Request) (*http.Response, error) {
		if atomic.AddInt32(&n, 1) < 3 {
			return makeResp(http.StatusServiceUnavailable, ""), nil
		}
		return makeResp(http.StatusOK, gerritJSON(`{}`)), nil
	}}
	c, _ := New("http://h", WithTransport(tr), WithRetry(fastRetry(503)), WithRateLimit(1, 1))
	var waits int32
	c.limiter.sleepFn = func(ctx context.Context, d time.Duration) error {
		atomic.AddInt32(&waits, 1) // count the admission waits without sleeping
		return nil
	}
	if _, err := c.Projects().Get(context.Background(), "p"); err != nil {
		t.Fatal(err)
	}
	// Burst admits the first attempt; the two retries each had to wait.
	if waits != 2 {
		t.Errorf("limiter waits = %d, want 2 (one per retry)", waits)
	}
}

// ── per-attempt timeout ───────────────────────────────────────────────────────

// stallServer starts a server whose handler blocks (after running prelude)
// until the client abandons the request or the test ends. An unread request
// body keeps net/http from noticing a closed connection, so handlers wait on
// an explicit stop channel too; it is closed before the server shuts down.
func stallServer(t *testing.T, prelude func(w http.ResponseWriter, r *http.Request) bool) *httptest.Server {
	t.Helper()
	stop := make(chan struct{})
	srv := makeServer(t, func(w http.ResponseWriter, r *http.Request) {
		if prelude != nil && !prelude(w, r) {
			return
		}
		select {
		case <-r.Context().Done():
		case <-stop:
		}
	})
	t.Cleanup(func() { close(stop) }) // runs before srv.Close (LIFO)
	return srv
}

func TestTimeout_SlowAttemptIsRetried(t *testing.T) {
	var n int32
	srv := stallServer(t, func(w http.ResponseWriter, r *http.Request) bool {
		if atomic.AddInt32(&n, 1) == 1 {
			return true // stall the first attempt
		}
		writeGerrit(t, w, `{"name":"ok"}`)
		return false
	})
	c := newClient(t, srv, WithTimeout(50*time.Millisecond), WithRetry(fastRetry(503)))
	p, err := c.Projects().Get(context.Background(), "p")
	if err != nil {
		t.Fatalf("expected the second attempt to succeed, got %v", err)
	}
	if p.Name != "ok" || atomic.LoadInt32(&n) != 2 {
		t.Errorf("name=%q attempts=%d", p.Name, n)
	}
}

func TestTimeout_SlowPOSTIsNotRetried(t *testing.T) {
	var n int32
	srv := stallServer(t, func(w http.ResponseWriter, r *http.Request) bool {
		atomic.AddInt32(&n, 1)
		return true
	})
	c := newClient(t, srv, WithTimeout(30*time.Millisecond), WithRetry(fastRetry(503)))
	_, err := c.Changes().Create(context.Background(), ChangeInput{Project: "p"})
	if err == nil || !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("expected deadline error, got %v", err)
	}
	if atomic.LoadInt32(&n) != 1 {
		t.Errorf("POST attempts = %d, want 1", n)
	}
}

func TestTimeout_CallerDeadlineWins(t *testing.T) {
	srv := stallServer(t, nil)
	c := newClient(t, srv, WithTimeout(time.Minute), WithRetry(fastRetry(503)))
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Millisecond)
	defer cancel()
	start := time.Now()
	if _, err := c.Projects().Get(ctx, "p"); !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("expected DeadlineExceeded, got %v", err)
	}
	if time.Since(start) > 5*time.Second {
		t.Error("caller deadline not honoured promptly")
	}
}

func TestTimeout_StreamingBodyNotCutShort(t *testing.T) {
	content := strings.Repeat("streamed-", 64)
	enc := base64.StdEncoding.EncodeToString([]byte(content))
	srv := makeServer(t, func(w http.ResponseWriter, r *http.Request) {
		fl, _ := w.(http.Flusher)
		// Deliver the body slowly, well beyond the per-attempt timeout.
		for i := 0; i < len(enc); i += 64 {
			end := i + 64
			if end > len(enc) {
				end = len(enc)
			}
			writeBody(t, w, enc[i:end])
			fl.Flush()
			time.Sleep(10 * time.Millisecond)
		}
	})
	c := newClient(t, srv, WithTimeout(40*time.Millisecond))
	r, err := c.Changes().GetContentReader(context.Background(), "1", "current", "f")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = r.Close() }()
	got, err := io.ReadAll(r)
	if err != nil {
		t.Fatalf("streaming read failed: %v", err)
	}
	if string(got) != content {
		t.Errorf("streamed content mismatch (%d bytes)", len(got))
	}
}

func TestTimeout_BufferedBodyIsCovered(t *testing.T) {
	srv := stallServer(t, func(w http.ResponseWriter, r *http.Request) bool {
		fl, _ := w.(http.Flusher)
		writeBody(t, w, `)]}'`+"\n"+`{"name":"`)
		fl.Flush()
		return true // never finish the body
	})
	c := newClient(t, srv, WithTimeout(40*time.Millisecond))
	_, err := c.Projects().Get(context.Background(), "p")
	if err == nil || !strings.Contains(err.Error(), "read body") {
		t.Fatalf("expected read-body timeout, got %v", err)
	}
}

func TestTimeout_Disabled(t *testing.T) {
	c, _ := mockServer(t, mockResponse{JSON: `{}`}, WithTimeout(0))
	ctx, cancel := c.attemptContext(context.Background(), &callConfig{})
	defer cancel()
	if _, ok := ctx.Deadline(); ok {
		t.Error("timeout 0 must not set a deadline")
	}
	if _, err := c.Projects().Get(context.Background(), "p"); err != nil {
		t.Fatal(err)
	}
	if c.HTTPClient().Timeout != 0 {
		t.Error("http.Client.Timeout must stay unset (it would cut streams short)")
	}
}

func TestTimeout_AppliesToCustomHTTPClient(t *testing.T) {
	srv := stallServer(t, nil)
	c := newClient(t, srv, WithHTTPClient(&http.Client{}), WithTimeout(30*time.Millisecond))
	start := time.Now()
	if _, err := c.Projects().Get(context.Background(), "p"); !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("expected DeadlineExceeded, got %v", err)
	}
	if time.Since(start) > 5*time.Second {
		t.Error("per-attempt timeout not applied to custom client")
	}
}

// ── public request API ────────────────────────────────────────────────────────

func TestDo_JSONRoundTrip(t *testing.T) {
	c, req := mockServer(t, mockResponse{JSON: `{"ok":true}`}, WithBasicAuth("u", "p"))
	var out struct {
		OK bool `json:"ok"`
	}
	err := c.Do(context.Background(), Request{
		Method: http.MethodPost,
		Path:   "plugins/my-plugin/things/" + EncodeID("a/b"),
		Query:  url.Values{"recursive": {""}, "n": {"5"}},
		Body:   map[string]string{"k": "v"},
		Header: http.Header{"X-Extra": {"1"}},
	}, &out)
	if err != nil {
		t.Fatal(err)
	}
	if !out.OK {
		t.Error("response not decoded")
	}
	if req.Method != http.MethodPost || req.Escaped != "/a/plugins/my-plugin/things/a%2Fb" {
		t.Errorf("method=%s path=%s", req.Method, req.Escaped)
	}
	if !strings.Contains(req.RawQuery, "recursive&") && !strings.HasSuffix(req.RawQuery, "recursive") {
		t.Errorf("bare flag not preserved: %q", req.RawQuery)
	}
	if req.Header.Get("Content-Type") != "application/json" || req.Header.Get("X-Extra") != "1" {
		t.Errorf("headers = %v", req.Header)
	}
	if req.BodyString() != `{"k":"v"}` {
		t.Errorf("body = %q", req.BodyString())
	}
}

func TestDo_DefaultsAndErrors(t *testing.T) {
	c, req := mockServer(t, mockResponse{Status: http.StatusNoContent})
	if err := c.Do(context.Background(), Request{Path: "x"}, nil); err != nil {
		t.Fatalf("empty body with nil out: %v", err)
	}
	if req.Method != http.MethodGet || req.Header.Get("Accept") != "application/json" {
		t.Errorf("defaults: method=%s accept=%s", req.Method, req.Header.Get("Accept"))
	}
	if err := c.Do(context.Background(), Request{Method: http.MethodPost, Path: "x", Body: make(chan int)}, nil); err == nil {
		t.Error("expected marshal error")
	}
	if _, err := c.DoRaw(context.Background(), Request{Method: http.MethodPost, Path: "x", Body: make(chan int)}); err == nil {
		t.Error("expected marshal error from DoRaw")
	}
	if _, err := c.DoStream(context.Background(), Request{Method: http.MethodPost, Path: "x", Body: make(chan int)}); err == nil {
		t.Error("expected marshal error from DoStream")
	}

	c404, _ := mockServer(t, mockResponse{Status: 404, Body: "missing"})
	if err := c404.Do(context.Background(), Request{Path: "x"}, nil); !IsNotFound(err) {
		t.Errorf("expected ErrNotFound, got %v", err)
	}
	if _, err := c404.DoRaw(context.Background(), Request{Path: "x"}); !IsNotFound(err) {
		t.Errorf("DoRaw: expected ErrNotFound, got %v", err)
	}
}

func TestDoRaw_RawBodyAndStatus(t *testing.T) {
	payload := base64.StdEncoding.EncodeToString([]byte("hello"))
	c, req := mockServer(t, mockResponse{Status: http.StatusOK, Header: map[string]string{"X-Fyi": "y"}, Body: payload})
	resp, err := c.DoRaw(context.Background(), Request{
		Method:      http.MethodPut,
		Path:        "changes/1/edit/f",
		RawBody:     []byte("raw-bytes"),
		ContentType: "application/octet-stream",
		Accept:      "text/plain",
	})
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != 200 || resp.Header.Get("X-Fyi") != "y" {
		t.Errorf("status=%d header=%v", resp.StatusCode, resp.Header)
	}
	if req.BodyString() != "raw-bytes" || req.Header.Get("Content-Type") != "application/octet-stream" || req.Header.Get("Accept") != "text/plain" {
		t.Errorf("raw body/headers not applied: %q %v", req.BodyString(), req.Header)
	}
	decoded, err := DecodeBase64Content(resp.Body)
	if err != nil || string(decoded) != "hello" {
		t.Errorf("DecodeBase64Content = %q, %v", decoded, err)
	}
}

func TestDo_IdempotentPOSTIsRetried(t *testing.T) {
	var n int32
	tr := &funcTransport{fn: func(*http.Request) (*http.Response, error) {
		if atomic.AddInt32(&n, 1) < 2 {
			return makeResp(http.StatusServiceUnavailable, ""), nil
		}
		return makeResp(http.StatusOK, gerritJSON(`{}`)), nil
	}}
	c, _ := New("http://h", WithTransport(tr), WithRetry(fastRetry(503)))
	err := c.Do(context.Background(), Request{Method: http.MethodPost, Path: "x", Body: struct{}{}, Idempotent: true}, nil)
	if err != nil || atomic.LoadInt32(&n) != 2 {
		t.Fatalf("err=%v attempts=%d", err, n)
	}
}

func TestDoStream_Base64Reader(t *testing.T) {
	content := "streamed via public API"
	c, _ := mockServer(t, mockResponse{Body: base64.StdEncoding.EncodeToString([]byte(content))})
	resp, err := c.DoStream(context.Background(), Request{Path: "changes/1/revisions/current/files/f/content"})
	if err != nil {
		t.Fatal(err)
	}
	r := Base64Reader(resp.Body)
	got, err := io.ReadAll(r)
	if err != nil {
		t.Fatal(err)
	}
	if err := r.Close(); err != nil {
		t.Fatal(err)
	}
	if string(got) != content || resp.StatusCode != 200 {
		t.Errorf("got %q status %d", got, resp.StatusCode)
	}

	c404, _ := mockServer(t, mockResponse{Status: 404})
	if _, err := c404.DoStream(context.Background(), Request{Path: "x"}); !IsNotFound(err) {
		t.Errorf("DoStream: expected ErrNotFound, got %v", err)
	}
}

// ── concurrent creators ───────────────────────────────────────────────────────

func TestProjectsCreate_ConflictReturnsExisting(t *testing.T) {
	var gets int32
	c, _ := mockServerFunc(t, func(r *http.Request) mockResponse {
		if r.Method == http.MethodPut {
			return mockResponse{Status: http.StatusConflict, Body: "project exists"}
		}
		if atomic.AddInt32(&gets, 1) == 1 {
			return mockResponse{Status: http.StatusNotFound, Body: "Not found"}
		}
		return mockResponse{JSON: `{"name":"p"}`}
	})
	p, err := c.Projects().Create(context.Background(), "p", CreateProjectInput{})
	if err != nil || p.Name != "p" {
		t.Fatalf("Create after conflict: %+v, %v", p, err)
	}
}

func TestGroupsEnsure_ConflictIsSuccess(t *testing.T) {
	c, _ := mockServerFunc(t, func(r *http.Request) mockResponse {
		if r.Method == http.MethodPut {
			return mockResponse{Status: http.StatusConflict, Body: "group exists"}
		}
		return mockResponse{Status: http.StatusNotFound, Body: "Not found"}
	})
	if err := c.Groups().Ensure(context.Background(), "g"); err != nil {
		t.Fatalf("Ensure after conflict: %v", err)
	}
}

func TestGroups_IDsAreEncoded(t *testing.T) {
	c, req := mockServer(t, mockResponse{JSON: `{}`})
	if _, err := c.Groups().Get(context.Background(), "team/a b"); err != nil {
		t.Fatal(err)
	}
	if req.Escaped != "/groups/team%2Fa%20b" {
		t.Errorf("escaped path = %q", req.Escaped)
	}
}
