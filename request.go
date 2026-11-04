package gerrit

import (
	"context"
	"io"
	"net/http"
	"net/url"
)

// Request describes a call to a REST endpoint this package does not wrap: a
// plugin's endpoints, or an API added in a newer Gerrit release. It goes
// through the same pipeline as every typed method (auth prefix and
// credentials, rate limiting, retries, per-attempt deadline, XSSI stripping,
// observer and error mapping), so extending the client never means bypassing
// its guarantees.
//
// Path is relative to the base URL ("plugins/foo/bar"); the "/a/" prefix is
// added automatically when the client is authenticated. Path segments built
// from user data must be percent-encoded, see EncodeID.
type Request struct {
	// Method is the HTTP method. Empty means GET.
	Method string
	// Path is the endpoint path relative to the base URL.
	Path string
	// Query holds query parameters. An empty value is sent as a bare flag
	// ("recursive"), as Gerrit expects.
	Query url.Values
	// Body, when non-nil, is JSON-encoded and sent with Content-Type
	// application/json (unless ContentType overrides it).
	Body any
	// RawBody, when non-nil, is sent as-is; it takes precedence over Body and
	// should be accompanied by ContentType.
	RawBody []byte
	// ContentType overrides the request Content-Type.
	ContentType string
	// Accept overrides the Accept header (default application/json).
	Accept string
	// Header adds extra request headers.
	Header http.Header
	// Idempotent marks a non-idempotent method (POST) as safe to retry after a
	// retryable status or post-send network error. GET/HEAD/PUT/DELETE are
	// retried regardless.
	Idempotent bool
}

func (r Request) method() string {
	if r.Method == "" {
		return http.MethodGet
	}
	return r.Method
}

func (r Request) config() *callConfig {
	return &callConfig{
		idempotent:  r.Idempotent,
		accept:      r.Accept,
		contentType: r.ContentType,
		header:      r.Header,
	}
}

// bodyBytes returns the encoded request body: RawBody as-is, Body JSON-encoded,
// nil when neither is set.
func (r Request) bodyBytes() ([]byte, error) {
	if r.RawBody != nil {
		return r.RawBody, nil
	}
	if r.Body != nil {
		return marshalBody(r.Body)
	}
	return nil, nil
}

// RawResponse is the buffered result of Client.DoRaw.
type RawResponse struct {
	StatusCode int
	Header     http.Header
	// Body is the response body with Gerrit's XSSI prefix removed. It is owned
	// by the caller.
	Body []byte
}

// Do performs req and decodes the JSON response into out (nil out skips
// decoding; an empty body, e.g. HTTP 204, is not an error). HTTP errors are
// returned as *APIError.
func (c *Client) Do(ctx context.Context, req Request, out any) error {
	body, err := req.bodyBytes()
	if err != nil {
		return err
	}
	raw, _, _, err := c.callBytes(ctx, req.method(), req.Path, req.Query, body, req.config())
	if err != nil {
		return err
	}
	return decodeJSON(raw, out)
}

// DoRaw performs req and returns the buffered, XSSI-stripped response. Use it
// for non-JSON payloads (base64 content, plain text) or when the status code
// matters (Gerrit answers some boolean queries with 200 vs 204).
func (c *Client) DoRaw(ctx context.Context, req Request) (*RawResponse, error) {
	body, err := req.bodyBytes()
	if err != nil {
		return nil, err
	}
	raw, header, status, err := c.callBytes(ctx, req.method(), req.Path, req.Query, body, req.config())
	if err != nil {
		return nil, err
	}
	return &RawResponse{StatusCode: status, Header: header, Body: raw}, nil
}

// DoStream performs req and returns the open response for the caller to read
// and close, without buffering the body or stripping an XSSI prefix. The
// per-attempt deadline covers only the wait for response headers; reading the
// body is bounded by ctx alone. The caller must close resp.Body.
func (c *Client) DoStream(ctx context.Context, req Request) (*http.Response, error) {
	body, err := req.bodyBytes()
	if err != nil {
		return nil, err
	}
	return c.callStream(ctx, req.method(), req.Path, req.Query, body, req.config())
}

// EncodeID percent-encodes an identifier (project name, change id, file path,
// group name) for use as a single path segment in Request.Path. Input that is
// already percent-encoded is normalised rather than double-encoded.
func EncodeID(id string) string { return encodeID(id) }

// DecodeBase64Content decodes the base64 text Gerrit returns from its file,
// commit-message and patch content endpoints, for use with DoRaw.
func DecodeBase64Content(body []byte) ([]byte, error) { return decodeBase64Content(body) }

// Base64Reader wraps a base64-encoded stream (such as a DoStream body for a
// file content endpoint) in a decoding reader; closing it closes the stream.
func Base64Reader(body io.ReadCloser) io.ReadCloser { return newBase64ReadCloser(body) }
