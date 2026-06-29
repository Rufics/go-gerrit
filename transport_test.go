package gerrit

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

// timeoutErr is a retryable net.Error.
type timeoutErr struct{}

func (timeoutErr) Error() string   { return "i/o timeout" }
func (timeoutErr) Timeout() bool   { return true }
func (timeoutErr) Temporary() bool { return true }

func fastRetry(statuses ...int) RetryPolicy {
	return RetryPolicy{MaxAttempts: 4, BaseDelay: time.Millisecond, MaxDelay: 2 * time.Millisecond, RetryableStatus: statuses, RespectRetryAfter: true}
}

func TestRetry_RetriesOn503(t *testing.T) {
	var n int32
	tr := &funcTransport{fn: func(req *http.Request) (*http.Response, error) {
		if atomic.AddInt32(&n, 1) < 3 {
			return makeResp(http.StatusServiceUnavailable, ""), nil
		}
		return makeResp(http.StatusOK, gerritJSON(`{"name":"ok"}`)), nil
	}}
	c, err := New("http://h", WithTransport(tr), WithRetry(fastRetry(503)))
	if err != nil {
		t.Fatal(err)
	}
	p, err := c.Projects().Get(context.Background(), "p")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if p.Name != "ok" {
		t.Errorf("Name = %q", p.Name)
	}
	if got := atomic.LoadInt32(&n); got != 3 {
		t.Errorf("attempts = %d, want 3", got)
	}
}

func TestRetry_GivesUpAndReturnsAPIError(t *testing.T) {
	var n int32
	tr := &funcTransport{fn: func(req *http.Request) (*http.Response, error) {
		atomic.AddInt32(&n, 1)
		return makeResp(http.StatusServiceUnavailable, "still down"), nil
	}}
	c, _ := New("http://h", WithTransport(tr), WithRetry(fastRetry(503)))
	_, err := c.Projects().Get(context.Background(), "p")
	if !errors.Is(err, ErrServer) {
		t.Fatalf("expected ErrServer, got %v", err)
	}
	if got := atomic.LoadInt32(&n); got != 4 {
		t.Errorf("attempts = %d, want 4 (MaxAttempts)", got)
	}
}

func TestRetry_POSTNotRetriedByDefault(t *testing.T) {
	var n int32
	tr := &funcTransport{fn: func(req *http.Request) (*http.Response, error) {
		atomic.AddInt32(&n, 1)
		return makeResp(http.StatusServiceUnavailable, ""), nil
	}}
	c, _ := New("http://h", WithTransport(tr), WithRetry(fastRetry(503)))
	_, err := c.Projects().SetAccess(context.Background(), "p", SetAccessInput{})
	if !errors.Is(err, ErrServer) {
		t.Fatalf("expected ErrServer, got %v", err)
	}
	if got := atomic.LoadInt32(&n); got != 1 {
		t.Errorf("POST attempts = %d, want 1 (no retry)", got)
	}
}

func TestRetry_NetworkErrorRetriedForGET(t *testing.T) {
	var n int32
	tr := &funcTransport{fn: func(req *http.Request) (*http.Response, error) {
		if atomic.AddInt32(&n, 1) < 2 {
			return nil, timeoutErr{}
		}
		return makeResp(http.StatusOK, gerritJSON(`{"name":"ok"}`)), nil
	}}
	c, _ := New("http://h", WithTransport(tr), WithRetry(fastRetry(503)))
	if _, err := c.Projects().Get(context.Background(), "p"); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got := atomic.LoadInt32(&n); got != 2 {
		t.Errorf("attempts = %d, want 2", got)
	}
}

func TestRetry_ContextCancelledDuringBackoff(t *testing.T) {
	tr := &funcTransport{fn: func(req *http.Request) (*http.Response, error) {
		return makeResp(http.StatusServiceUnavailable, ""), nil
	}}
	// Large backoff so the deadline fires during the wait.
	c, _ := New("http://h", WithTransport(tr),
		WithRetry(RetryPolicy{MaxAttempts: 5, BaseDelay: time.Second, MaxDelay: time.Second, RetryableStatus: []int{503}}))
	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Millisecond)
	defer cancel()
	_, err := c.Projects().Get(ctx, "p")
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("expected DeadlineExceeded, got %v", err)
	}
}

func TestParseRetryAfter(t *testing.T) {
	now := time.Unix(1000, 0)
	if d := parseRetryAfter("5", now); d != 5*time.Second {
		t.Errorf("seconds: got %v", d)
	}
	if d := parseRetryAfter("", now); d != 0 {
		t.Errorf("empty: got %v", d)
	}
	httpDate := now.Add(10 * time.Second).UTC().Format(http.TimeFormat)
	if d := parseRetryAfter(httpDate, now); d <= 0 {
		t.Errorf("http-date: got %v", d)
	}
}

func TestObserver_ReceivesRedactedURL(t *testing.T) {
	var seen string
	obs := ObserverFuncs{Request: func(i RequestInfo) { seen = i.URL }}
	c, _ := mockServer(t, mockResponse{JSON: `{}`}, WithBasicAuth("u", "p"), WithObserver(obs))
	if _, err := c.Projects().Get(context.Background(), "p"); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(seen, "/a/projects/p") {
		t.Errorf("observer URL = %q", seen)
	}
}
