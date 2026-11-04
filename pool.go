package gerrit

import (
	"bytes"
	"sync"
)

// maxPooledBuf caps the capacity of a buffer returned to bufPool, so a
// transiently large body (a big change list, a file's content) does not pin
// megabytes of memory in the pool for the process lifetime.
const maxPooledBuf = 1 << 20 // 1 MiB

// bufPool recycles bytes.Buffers used to read response bodies. Reusing them
// removes most per-request heap allocations and GC pressure under load. It is
// safe for concurrent use.
//
// Request bodies are deliberately NOT pooled: net/http may keep reading a
// request body after Do returns (see marshalBody).
var bufPool = sync.Pool{New: func() any { return new(bytes.Buffer) }}

// getBuf returns a reset buffer from the pool.
func getBuf() *bytes.Buffer {
	b := bufPool.Get().(*bytes.Buffer)
	b.Reset()
	return b
}

// putBuf returns b to the pool unless it has grown beyond maxPooledBuf.
func putBuf(b *bytes.Buffer) {
	if b == nil || b.Cap() > maxPooledBuf {
		return
	}
	bufPool.Put(b)
}
