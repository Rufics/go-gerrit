package gerrit

import (
	"context"
	"encoding/base64"
	"io"
	"net/http"
	"net/url"
)

// stream issues a GET and hands back the open response body for the caller to
// read and close, without buffering the whole payload. It reuses the shared
// roundtrip pipeline (rate limiting, retries, auth, error mapping); a GET has no
// request body to replay, so retries are safe.
func (c *Client) stream(ctx context.Context, path string, query url.Values) (io.ReadCloser, http.Header, error) {
	resp, err := c.roundtrip(ctx, http.MethodGet, path, query, nil, &callConfig{})
	if err != nil {
		return nil, nil, err
	}
	return resp.Body, resp.Header, nil
}

// base64ReadCloser streams base64-decoded bytes while closing the underlying
// response body.
type base64ReadCloser struct {
	dec  io.Reader
	body io.Closer
}

func newBase64ReadCloser(body io.ReadCloser) *base64ReadCloser {
	return &base64ReadCloser{
		dec:  base64.NewDecoder(base64.StdEncoding, body),
		body: body,
	}
}

func (b *base64ReadCloser) Read(p []byte) (int, error) { return b.dec.Read(p) }
func (b *base64ReadCloser) Close() error               { return b.body.Close() }

// GetContentReader streams the (base64-decoded) content of a file in a revision.
// Unlike GetContent it never buffers the whole file, so it is suited to large
// files. The caller must close the returned reader.
func (s *ChangesService) GetContentReader(ctx context.Context, id, rev, file string) (io.ReadCloser, error) {
	body, _, err := s.client.stream(ctx, revPath(id, rev, "files/"+encodeID(file)+"/content"), nil)
	if err != nil {
		return nil, err
	}
	return newBase64ReadCloser(body), nil
}

// GetPatchReader streams a revision's patch. When zip is true the body is a
// binary zip archive (returned as-is); otherwise it is base64 text, decoded on
// the fly. The caller must close the returned reader.
func (s *ChangesService) GetPatchReader(ctx context.Context, id, rev string, zip bool) (io.ReadCloser, error) {
	q := url.Values{}
	boolFlag(q, "zip", zip)
	body, _, err := s.client.stream(ctx, revPath(id, rev, "patch"), q)
	if err != nil {
		return nil, err
	}
	if zip {
		return body, nil
	}
	return newBase64ReadCloser(body), nil
}
