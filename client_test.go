package gerrit

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"testing"
)

// ── New / BaseURL ─────────────────────────────────────────────────────────────

func TestNew_RejectsBadURL(t *testing.T) {
	for _, in := range []string{"", "   ", "example.com", "/no/scheme", "http://%zz"} {
		if _, err := New(in); err == nil {
			t.Errorf("New(%q) expected error", in)
		}
	}
}

func TestNew_TrimsTrailingSlash(t *testing.T) {
	c, err := New("http://example.com/")
	if err != nil {
		t.Fatal(err)
	}
	if c.BaseURL() != "http://example.com" {
		t.Errorf("BaseURL = %q", c.BaseURL())
	}
}

func TestNew_DefaultHTTPClient(t *testing.T) {
	c, err := New("http://example.com")
	if err != nil {
		t.Fatal(err)
	}
	if c.HTTPClient() == nil {
		t.Fatal("expected non-nil http client")
	}
}

func TestNew_CustomHTTPClient(t *testing.T) {
	custom := &http.Client{}
	c, err := New("http://example.com", WithHTTPClient(custom))
	if err != nil {
		t.Fatal(err)
	}
	if c.HTTPClient() != custom {
		t.Fatal("expected custom http client")
	}
}

// ── auth & endpoint prefixing ─────────────────────────────────────────────────

func TestResolveURL_AnonymousNoPrefix(t *testing.T) {
	c, req := mockServer(t, mockResponse{JSON: `{}`})
	if _, err := c.Projects().Get(context.Background(), "p"); err != nil {
		t.Fatal(err)
	}
	if req.Path != "/projects/p" {
		t.Errorf("path = %q, want /projects/p", req.Path)
	}
	if req.Header.Get("Authorization") != "" {
		t.Errorf("unexpected Authorization header: %q", req.Header.Get("Authorization"))
	}
}

func TestResolveURL_BasicAuthAddsPrefixAndHeader(t *testing.T) {
	c, req := mockServer(t, mockResponse{JSON: `{}`}, WithBasicAuth("u", "p"))
	if _, err := c.Projects().Get(context.Background(), "p"); err != nil {
		t.Fatal(err)
	}
	if req.Path != "/a/projects/p" {
		t.Errorf("path = %q, want /a/projects/p", req.Path)
	}
	if !strings.HasPrefix(req.Header.Get("Authorization"), "Basic ") {
		t.Errorf("Authorization = %q, want Basic ...", req.Header.Get("Authorization"))
	}
}

func TestResolveURL_AccessToken(t *testing.T) {
	c, req := mockServer(t, mockResponse{JSON: `{}`}, WithAccessToken("tok123"))
	if _, err := c.Projects().Get(context.Background(), "p"); err != nil {
		t.Fatal(err)
	}
	if req.Path != "/a/projects/p" {
		t.Errorf("path = %q, want /a/projects/p", req.Path)
	}
	if got := req.Query.Get("access_token"); got != "tok123" {
		t.Errorf("access_token = %q, want tok123", got)
	}
	if req.Header.Get("Authorization") != "" {
		t.Errorf("token auth must not send an Authorization header")
	}
}

func TestRequest_SetsUserAgentAndRequestID(t *testing.T) {
	c, req := mockServer(t, mockResponse{JSON: `{}`})
	if _, err := c.Projects().Get(context.Background(), "p"); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(req.Header.Get("User-Agent"), "go-gerrit/") {
		t.Errorf("User-Agent = %q", req.Header.Get("User-Agent"))
	}
	if req.Header.Get("X-Request-Id") == "" {
		t.Error("expected X-Request-Id header")
	}
}

// ── XSSI / decode behaviour ───────────────────────────────────────────────────

func TestExecute_StripsXSSIPrefix(t *testing.T) {
	c, _ := mockServer(t, mockResponse{JSON: `{"name":"value"}`})
	p, err := c.Projects().Get(context.Background(), "x")
	if err != nil {
		t.Fatal(err)
	}
	if p.Name != "value" {
		t.Errorf("Name = %q", p.Name)
	}
}

func TestExecute_NoXSSIPrefix(t *testing.T) {
	c, _ := mockServer(t, mockResponse{Body: `{"name":"value"}`})
	p, err := c.Projects().Get(context.Background(), "x")
	if err != nil {
		t.Fatal(err)
	}
	if p.Name != "value" {
		t.Errorf("Name = %q", p.Name)
	}
}

func TestExecute_NetworkErrorWrapped(t *testing.T) {
	netErr := errors.New("dial fail")
	c, err := New("http://example.com",
		WithTransport(&errTransport{err: netErr}),
		WithRetry(RetryPolicy{MaxAttempts: 1}))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := c.Projects().Get(context.Background(), "p"); err == nil || !strings.Contains(err.Error(), "dial fail") {
		t.Fatalf("expected wrapped network error, got %v", err)
	}
}

func TestExecute_ContextCancelled(t *testing.T) {
	c, _ := mockServer(t, mockResponse{JSON: `{}`})
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := c.Projects().Get(ctx, "p"); !errors.Is(err, context.Canceled) {
		t.Fatalf("expected context.Canceled, got %v", err)
	}
}

func TestExecute_MaxResponseBytes(t *testing.T) {
	c, _ := mockServer(t, mockResponse{JSON: `{"name":"` + strings.Repeat("x", 1024) + `"}`}, WithMaxResponseBytes(64))
	if _, err := c.Projects().Get(context.Background(), "p"); err == nil {
		t.Fatal("expected oversize response error")
	}
}
