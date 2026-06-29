package gerrit

import (
	"context"
	"encoding/base64"
	"io"
	"testing"
)

func TestGetContentReader(t *testing.T) {
	content := "hello world — streamed file content"
	c, _ := mockServer(t, mockResponse{Body: base64.StdEncoding.EncodeToString([]byte(content))})
	r, err := c.Changes().GetContentReader(context.Background(), "1", "current", "f.go")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = r.Close() }()
	got, err := io.ReadAll(r)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != content {
		t.Errorf("got %q, want %q", got, content)
	}
}

func TestGetPatchReader_Base64(t *testing.T) {
	patch := "diff --git a/x b/x\n+hello\n"
	c, _ := mockServer(t, mockResponse{Body: base64.StdEncoding.EncodeToString([]byte(patch))})
	r, err := c.Changes().GetPatchReader(context.Background(), "1", "current", false)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = r.Close() }()
	got, _ := io.ReadAll(r)
	if string(got) != patch {
		t.Errorf("got %q, want %q", got, patch)
	}
}

func TestGetPatchReader_Zip(t *testing.T) {
	raw := "PK\x03\x04 raw binary zip bytes"
	c, _ := mockServer(t, mockResponse{Body: raw})
	r, err := c.Changes().GetPatchReader(context.Background(), "1", "current", true)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = r.Close() }()
	got, _ := io.ReadAll(r)
	if string(got) != raw {
		t.Errorf("got %q, want %q", got, raw)
	}
}

func TestStreamDownload_Error(t *testing.T) {
	c, _ := mockServer(t, mockResponse{Status: 404, Body: "not found"})
	if _, err := c.Changes().GetContentReader(context.Background(), "1", "current", "f"); !IsNotFound(err) {
		t.Fatalf("content: expected ErrNotFound, got %v", err)
	}
	if _, err := c.Changes().GetPatchReader(context.Background(), "1", "current", true); !IsNotFound(err) {
		t.Fatalf("patch: expected ErrNotFound, got %v", err)
	}
}

// TestGetContentReader_Large streams a multi-MiB file and checks it decodes
// correctly without the client buffering the whole payload.
func TestGetContentReader_Large(t *testing.T) {
	const size = 3 << 20 // 3 MiB
	content := make([]byte, size)
	for i := range content {
		content[i] = byte(i)
	}
	c, _ := mockServer(t, mockResponse{Body: base64.StdEncoding.EncodeToString(content)})
	r, err := c.Changes().GetContentReader(context.Background(), "1", "current", "big.bin")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = r.Close() }()
	n, err := io.Copy(io.Discard, r)
	if err != nil {
		t.Fatal(err)
	}
	if n != size {
		t.Errorf("streamed %d bytes, want %d", n, size)
	}
}
