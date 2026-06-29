package gerrit

import (
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
)

// ── server / client helpers ──────────────────────────────────────────────────

// makeServer creates a test HTTP server and registers cleanup on t.
func makeServer(t *testing.T, fn http.HandlerFunc) *httptest.Server {
	t.Helper()
	srv := httptest.NewServer(fn)
	t.Cleanup(srv.Close)
	return srv
}

// newClient returns a *Client pointing at srv with retries disabled (for
// deterministic single-request tests). Pass extra options to override.
func newClient(t *testing.T, srv *httptest.Server, opts ...Option) *Client {
	t.Helper()
	all := append([]Option{WithRetry(RetryPolicy{MaxAttempts: 1})}, opts...)
	c, err := New(srv.URL, all...)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	return c
}

// gerritJSON wraps a raw JSON string with Gerrit's anti-XSSI prefix.
func gerritJSON(s string) string { return ")]}'\n" + s }

// writeGerrit writes a Gerrit-style JSON response, failing the test on a write
// error.
func writeGerrit(t *testing.T, w http.ResponseWriter, body string) {
	t.Helper()
	writeBody(t, w, gerritJSON(body))
}

// writeBody writes body to w, failing the test if the write fails.
func writeBody(t *testing.T, w http.ResponseWriter, body string) {
	t.Helper()
	if _, err := io.WriteString(w, body); err != nil {
		t.Errorf("write response body: %v", err)
	}
}

// ── declarative mock responses ───────────────────────────────────────────────

// mockResponse declares what a test server returns: status, headers and body.
// The zero value is HTTP 200 with an empty body. Set JSON for a Gerrit JSON
// body (automatically wrapped with the anti-XSSI prefix); use Body for a raw,
// non-JSON body (e.g. an error message or base64 content).
type mockResponse struct {
	Status int               // defaults to 200
	Header map[string]string // response headers
	JSON   string            // JSON body, XSSI-wrapped; takes precedence over Body
	Body   string            // raw body
}

// write applies the response to w, failing the test on a write error.
func (m mockResponse) write(t *testing.T, w http.ResponseWriter) {
	t.Helper()
	for k, v := range m.Header {
		w.Header().Set(k, v)
	}
	if m.Status != 0 {
		w.WriteHeader(m.Status)
	}
	switch {
	case m.JSON != "":
		writeGerrit(t, w, m.JSON)
	case m.Body != "":
		writeBody(t, w, m.Body)
	}
}

// capturedRequest records the request a mock server received so a test can
// assert the method, URL path, query, headers and body in one place.
type capturedRequest struct {
	Method   string
	Path     string // r.URL.Path (decoded)
	Escaped  string // r.URL.EscapedPath()
	RawQuery string
	Query    url.Values
	Header   http.Header
	Body     []byte
}

// BodyString returns the captured request body as a string.
func (c *capturedRequest) BodyString() string { return string(c.Body) }

// mockServer starts a recording test server that replies to every request with
// the same response, returning a client and a pointer to the latest captured
// request. Extra client options (e.g. WithBasicAuth) may be supplied.
func mockServer(t *testing.T, resp mockResponse, opts ...Option) (*Client, *capturedRequest) {
	t.Helper()
	return mockServerFunc(t, func(*http.Request) mockResponse { return resp }, opts...)
}

// mockServerFunc is like mockServer but chooses the response per request,
// allowing different replies for, say, GET vs PUT, or for successive pages.
func mockServerFunc(t *testing.T, respond func(*http.Request) mockResponse, opts ...Option) (*Client, *capturedRequest) {
	t.Helper()
	captured := &capturedRequest{}
	srv := makeServer(t, func(w http.ResponseWriter, r *http.Request) {
		body, err := io.ReadAll(r.Body)
		if err != nil {
			t.Errorf("read request body: %v", err)
		}
		*captured = capturedRequest{
			Method:   r.Method,
			Path:     r.URL.Path,
			Escaped:  r.URL.EscapedPath(),
			RawQuery: r.URL.RawQuery,
			Query:    r.URL.Query(),
			Header:   r.Header.Clone(),
			Body:     body,
		}
		respond(r).write(t, w)
	})
	return newClient(t, srv, opts...), captured
}

// ── transport stubs for mechanics tests ──────────────────────────────────────

// errTransport is an http.RoundTripper that always returns an error.
type errTransport struct{ err error }

func (t *errTransport) RoundTrip(_ *http.Request) (*http.Response, error) { return nil, t.err }

// funcTransport is an http.RoundTripper backed by a function.
type funcTransport struct {
	fn func(*http.Request) (*http.Response, error)
}

func (t *funcTransport) RoundTrip(req *http.Request) (*http.Response, error) { return t.fn(req) }

// makeResp builds an *http.Response with the given status and body.
func makeResp(status int, body string) *http.Response {
	return &http.Response{
		StatusCode: status,
		Status:     http.StatusText(status),
		Header:     make(http.Header),
		Body:       io.NopCloser(strings.NewReader(body)),
	}
}
