package gerrit

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"sync"
	"testing"
)

// TestPool_ConcurrentRequestsNoAliasing fires many goroutines through one client
// against a server that echoes a per-request id, asserting each goroutine decodes
// exactly its own value. Run with -race, it catches any pooled-buffer aliasing or
// data race between concurrent requests.
func TestPool_ConcurrentRequestsNoAliasing(t *testing.T) {
	srv := makeServer(t, func(w http.ResponseWriter, r *http.Request) {
		writeGerrit(t, w, `{"name":"`+r.URL.Query().Get("id")+`"}`)
	})
	c := newClient(t, srv)

	const goroutines, iters = 32, 40
	var wg sync.WaitGroup
	errCh := make(chan error, goroutines)
	for g := 0; g < goroutines; g++ {
		wg.Add(1)
		go func(g int) {
			defer wg.Done()
			for i := 0; i < iters; i++ {
				want := fmt.Sprintf("g%d-i%d", g, i)
				var got ProjectInfo
				if err := c.callJSON(context.Background(), http.MethodGet, "projects/x", url.Values{"id": {want}}, nil, &got); err != nil {
					errCh <- err
					return
				}
				if got.Name != want {
					errCh <- fmt.Errorf("buffer aliasing: got %q, want %q", got.Name, want)
					return
				}
			}
		}(g)
	}
	wg.Wait()
	close(errCh)
	for err := range errCh {
		t.Fatal(err)
	}
}

// TestPool_ParallelGetPut hammers getBuf/putBuf from many goroutines. sync.Pool
// is lock-free for the common path; this guards against corruption/deadlock and,
// under -race, data races.
func TestPool_ParallelGetPut(t *testing.T) {
	var wg sync.WaitGroup
	for i := 0; i < 64; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := 0; j < 1000; j++ {
				b := getBuf()
				b.WriteString("payload")
				if b.String() != "payload" {
					t.Errorf("pool buffer corruption: %q", b.String())
				}
				putBuf(b)
			}
		}()
	}
	wg.Wait()
}
