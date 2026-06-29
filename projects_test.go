package gerrit

import (
	"context"
	"errors"
	"net/http"
	"testing"
)

func TestProjects_ListSendsTypeAll(t *testing.T) {
	c, req := mockServer(t, mockResponse{JSON: `{"myproject":{"id":"myproject","name":"myproject"}}`})
	projects, err := c.Projects().List(context.Background(), ProjectListOptions{Type: "ALL"})
	if err != nil {
		t.Fatal(err)
	}
	if req.Query.Get("type") != "ALL" {
		t.Errorf("query = %q", req.RawQuery)
	}
	if _, ok := projects["myproject"]; !ok {
		t.Error("expected myproject")
	}
}

func TestProjects_GetEncodesID(t *testing.T) {
	c, req := mockServer(t, mockResponse{JSON: `{"id":"a%2Fb","name":"a/b"}`})
	if _, err := c.Projects().Get(context.Background(), "a/b"); err != nil {
		t.Fatal(err)
	}
	if req.Escaped != "/projects/a%2Fb" {
		t.Errorf("escaped path = %q, want /projects/a%%2Fb", req.Escaped)
	}
}

func TestProjects_CreateIdempotent(t *testing.T) {
	t.Run("exists: no PUT", func(t *testing.T) {
		c, req := mockServerFunc(t, func(r *http.Request) mockResponse {
			if r.Method == http.MethodPut {
				return mockResponse{Status: http.StatusInternalServerError}
			}
			return mockResponse{JSON: `{"name":"p"}`}
		})
		if _, err := c.Projects().Create(context.Background(), "p", CreateProjectInput{}); err != nil {
			t.Fatal(err)
		}
		if req.Method != http.MethodGet {
			t.Errorf("last request was %s, want GET (PUT must not be sent)", req.Method)
		}
	})

	t.Run("not found: PUT", func(t *testing.T) {
		c, req := mockServerFunc(t, func(r *http.Request) mockResponse {
			if r.Method == http.MethodGet {
				return mockResponse{Status: http.StatusNotFound, Body: "not found"}
			}
			return mockResponse{JSON: `{"name":"p"}`}
		})
		if _, err := c.Projects().Create(context.Background(), "p", CreateProjectInput{Description: "d"}); err != nil {
			t.Fatal(err)
		}
		if req.Method != http.MethodPut {
			t.Errorf("last request was %s, want PUT", req.Method)
		}
	})

	t.Run("other error propagates", func(t *testing.T) {
		c, _ := mockServer(t, mockResponse{Status: http.StatusInternalServerError, Body: "boom"})
		if _, err := c.Projects().Create(context.Background(), "p", CreateProjectInput{}); !errors.Is(err, ErrServer) {
			t.Errorf("expected ErrServer, got %v", err)
		}
	})

	t.Run("put error propagates", func(t *testing.T) {
		c, _ := mockServerFunc(t, func(r *http.Request) mockResponse {
			if r.Method == http.MethodGet {
				return mockResponse{Status: http.StatusNotFound, Body: "no"}
			}
			return mockResponse{Status: http.StatusInternalServerError, Body: "boom"}
		})
		if _, err := c.Projects().Create(context.Background(), "p", CreateProjectInput{}); !errors.Is(err, ErrServer) {
			t.Errorf("expected ErrServer from PUT, got %v", err)
		}
	})
}

func TestProjects_DeleteIdempotent(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		c, _ := mockServer(t, mockResponse{Status: http.StatusNoContent})
		if err := c.Projects().Delete(context.Background(), "p"); err != nil {
			t.Fatal(err)
		}
	})
	t.Run("404 is nil", func(t *testing.T) {
		c, _ := mockServer(t, mockResponse{Status: http.StatusNotFound, Body: "no"})
		if err := c.Projects().Delete(context.Background(), "p"); err != nil {
			t.Fatalf("want nil, got %v", err)
		}
	})
	t.Run("403 propagates", func(t *testing.T) {
		c, _ := mockServer(t, mockResponse{Status: http.StatusForbidden, Body: "no"})
		if err := c.Projects().Delete(context.Background(), "p"); !errors.Is(err, ErrForbidden) {
			t.Errorf("expected ErrForbidden, got %v", err)
		}
	})
}

func TestProjects_GetAccess(t *testing.T) {
	c, req := mockServer(t, mockResponse{JSON: `{"is_owner":true,"local":{"refs/heads/*":{"permissions":{"push":{"rules":{"g":{"action":"ALLOW"}}}}}}}`})
	access, err := c.Projects().GetAccess(context.Background(), "p")
	if err != nil {
		t.Fatal(err)
	}
	if req.Path != "/projects/p/access" {
		t.Errorf("path = %q", req.Path)
	}
	if !access.IsOwner {
		t.Error("IsOwner=false")
	}
	if _, ok := access.Local["refs/heads/*"]; !ok {
		t.Error("missing local section")
	}
}

func TestProjects_CheckAccessQuery(t *testing.T) {
	c, req := mockServer(t, mockResponse{JSON: `{"status":200,"message":"ok"}`})
	res, err := c.Projects().CheckAccess(context.Background(), "p", "1000", "refs/heads/main", "read")
	if err != nil {
		t.Fatal(err)
	}
	if req.Query.Get("account") != "1000" || req.Query.Get("ref") != "refs/heads/main" || req.Query.Get("perm") != "read" {
		t.Errorf("query = %q", req.RawQuery)
	}
	if res.Status != 200 {
		t.Errorf("status = %d", res.Status)
	}
}
