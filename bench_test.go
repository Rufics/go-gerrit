package gerrit

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"testing"
)

// benchClient builds a client whose transport replies with a fixed body, so a
// benchmark measures the client's own allocations rather than the network.
func benchClient(b *testing.B, body string) *Client {
	b.Helper()
	payload := []byte(body)
	tr := &funcTransport{fn: func(r *http.Request) (*http.Response, error) {
		if r.Body != nil {
			_, _ = io.Copy(io.Discard, r.Body)
			_ = r.Body.Close()
		}
		return &http.Response{
			StatusCode:    http.StatusOK,
			Status:        "200 OK",
			Header:        http.Header{"Content-Type": {"application/json"}},
			Body:          io.NopCloser(bytes.NewReader(payload)),
			ContentLength: int64(len(payload)),
		}, nil
	}}
	c, err := New("http://bench", WithTransport(tr), WithBasicAuth("u", "p"), WithRetry(RetryPolicy{MaxAttempts: 1}))
	if err != nil {
		b.Fatal(err)
	}
	return c
}

func largeChangeList(n int) string {
	var sb strings.Builder
	sb.WriteByte('[')
	for i := 0; i < n; i++ {
		if i > 0 {
			sb.WriteByte(',')
		}
		fmt.Fprintf(&sb, `{"id":"p~main~I%d","_number":%d,"subject":"change %d","status":"NEW"}`, i, i, i)
	}
	sb.WriteByte(']')
	return gerritJSON(sb.String())
}

func BenchmarkGetSmallJSON(b *testing.B) {
	c := benchClient(b, gerritJSON(`{"id":"p","name":"p","state":"ACTIVE"}`))
	ctx := context.Background()
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if _, err := c.Projects().Get(ctx, "p"); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkQueryLargeList(b *testing.B) {
	c := benchClient(b, largeChangeList(500))
	ctx := context.Background()
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if _, err := c.Changes().Query(ctx, ChangeQueryOptions{Query: "status:open"}); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkCreatePOST(b *testing.B) {
	c := benchClient(b, gerritJSON(`{"id":"p~main~I1","_number":1}`))
	ctx := context.Background()
	in := ChangeInput{Project: "p", Branch: "main", Subject: "hello"}
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if _, err := c.Changes().Create(ctx, in); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkParallelGet(b *testing.B) {
	c := benchClient(b, gerritJSON(`{"id":"p","name":"p"}`))
	b.ReportAllocs()
	b.ResetTimer()
	b.RunParallel(func(pb *testing.PB) {
		ctx := context.Background()
		for pb.Next() {
			if _, err := c.Projects().Get(ctx, "p"); err != nil {
				b.Fatal(err)
			}
		}
	})
}

func BenchmarkResolveURL(b *testing.B) {
	c, err := New("http://h", WithBasicAuth("u", "p"))
	if err != nil {
		b.Fatal(err)
	}
	q := url.Values{"type": {"ALL"}}
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		_, _ = c.resolveURL("projects/", q)
	}
}

func BenchmarkEncodeQuery(b *testing.B) {
	q := url.Values{"q": {"status:open"}, "n": {"50"}, "o": {"CURRENT_REVISION", "LABELS"}}
	b.ReportAllocs()
	for i := 0; i < b.N; i++ {
		_ = encodeQuery(q)
	}
}
