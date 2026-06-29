package gerrit

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"testing"
)

func TestGroups_GetNotFound(t *testing.T) {
	c, _ := mockServer(t, mockResponse{Status: http.StatusNotFound, Body: "Not Found"})
	if _, err := c.Groups().Get(context.Background(), "g"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("expected ErrNotFound, got %v", err)
	}
}

func TestGroups_EnsureGlobalSkipped(t *testing.T) {
	c, err := New("http://127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	if err := c.Groups().Ensure(context.Background(), "global:Registered-Users"); err != nil {
		t.Fatalf("expected nil for global: group, got %v", err)
	}
}

func TestGroups_EnsureExistsNoCreate(t *testing.T) {
	c, req := mockServerFunc(t, func(r *http.Request) mockResponse {
		if r.Method == http.MethodPut {
			return mockResponse{Status: http.StatusInternalServerError}
		}
		return mockResponse{JSON: `{"name":"g"}`}
	})
	if err := c.Groups().Ensure(context.Background(), "g"); err != nil {
		t.Fatal(err)
	}
	if req.Method != http.MethodGet {
		t.Errorf("last request was %s, want GET (PUT must not be sent)", req.Method)
	}
}

func TestGroups_EnsureCreatesWhenMissing(t *testing.T) {
	c, req := mockServerFunc(t, func(r *http.Request) mockResponse {
		if r.Method == http.MethodGet {
			return mockResponse{Status: http.StatusNotFound, Body: "Not Found"}
		}
		return mockResponse{JSON: `{"name":"g"}`}
	})
	if err := c.Groups().Ensure(context.Background(), "g"); err != nil {
		t.Fatal(err)
	}
	if req.Method != http.MethodPut {
		t.Errorf("last request was %s, want PUT", req.Method)
	}
}

func TestGroups_DeleteCases(t *testing.T) {
	t.Run("global skipped", func(t *testing.T) {
		c, _ := New("http://127.0.0.1:0")
		if err := c.Groups().Delete(context.Background(), "global:Anonymous-Users"); err != nil {
			t.Fatal(err)
		}
	})
	t.Run("success", func(t *testing.T) {
		c, _ := mockServer(t, mockResponse{Status: http.StatusNoContent})
		if err := c.Groups().Delete(context.Background(), "g"); err != nil {
			t.Fatal(err)
		}
	})
	t.Run("404 not-found body is nil", func(t *testing.T) {
		c, _ := mockServer(t, mockResponse{Status: http.StatusNotFound, Body: "Group Not Found"})
		if err := c.Groups().Delete(context.Background(), "g"); err != nil {
			t.Fatalf("want nil, got %v", err)
		}
	})
	t.Run("deletion disabled error", func(t *testing.T) {
		c, _ := mockServer(t, mockResponse{Status: http.StatusNotFound, Body: "deletion of group is not enabled"})
		err := c.Groups().Delete(context.Background(), "g")
		if err == nil || !strings.Contains(err.Error(), "enableDeleteGroup") {
			t.Fatalf("expected enableDeleteGroup error, got %v", err)
		}
	})
	t.Run("other 404 body returns APIError", func(t *testing.T) {
		c, _ := mockServer(t, mockResponse{Status: http.StatusNotFound, Body: "unknown reason"})
		err := c.Groups().Delete(context.Background(), "g")
		if _, ok := AsAPIError(err); !ok {
			t.Fatalf("expected *APIError, got %T", err)
		}
	})
	t.Run("500 propagates", func(t *testing.T) {
		c, _ := mockServer(t, mockResponse{Status: http.StatusInternalServerError, Body: "boom"})
		if err := c.Groups().Delete(context.Background(), "g"); !errors.Is(err, ErrServer) {
			t.Errorf("expected ErrServer, got %v", err)
		}
	})
}

func TestGroups_MembersRecursiveFlag(t *testing.T) {
	c, req := mockServer(t, mockResponse{JSON: `[{"_account_id":1}]`})
	if _, err := c.Groups().Members(context.Background(), "g", true); err != nil {
		t.Fatal(err)
	}
	if !req.Query.Has("recursive") || req.Query.Get("recursive") != "" {
		t.Errorf("query = %q, want a bare 'recursive' flag", req.RawQuery)
	}
}
