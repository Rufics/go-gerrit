package gerrit

import (
	"context"
	"errors"
	"net/http"
	"testing"
)

func TestChanges_QueryIter(t *testing.T) {
	var calls int
	c, _ := mockServerFunc(t, func(r *http.Request) mockResponse {
		calls++
		if s := r.URL.Query().Get("S"); s == "" || s == "0" {
			return mockResponse{JSON: `[{"id":"a","_number":1},{"id":"b","_number":2,"_more_changes":true}]`}
		}
		return mockResponse{JSON: `[{"id":"c","_number":3}]`}
	})
	var seen []int
	err := c.Changes().QueryIter(context.Background(), "status:open", ListOptions{Limit: 2, NoLimit: true}, func(page []ChangeInfo) error {
		for _, ch := range page {
			seen = append(seen, ch.Number)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(seen) != 3 || calls != 2 {
		t.Errorf("seen=%v calls=%d", seen, calls)
	}
}

func TestChanges_QueryIter_YieldError(t *testing.T) {
	c, _ := mockServer(t, mockResponse{JSON: `[{"id":"a","_number":1}]`})
	boom := errors.New("stop")
	err := c.Changes().QueryIter(context.Background(), "x", ListOptions{}, func([]ChangeInfo) error { return boom })
	if !errors.Is(err, boom) {
		t.Fatalf("expected yield error, got %v", err)
	}
}

func TestAccounts_QueryIter(t *testing.T) {
	c, _ := mockServer(t, mockResponse{JSON: `[{"_account_id":1}]`})
	var n int
	err := c.Accounts().QueryIter(context.Background(), "is:active", ListOptions{}, func(page []AccountInfo) error {
		n += len(page)
		return nil
	})
	if err != nil || n != 1 {
		t.Fatalf("n=%d err=%v", n, err)
	}
}

func TestChanges_QueryMulti(t *testing.T) {
	c, req := mockServer(t, mockResponse{JSON: `[[{"id":"a","_number":1}],[{"id":"b","_number":2}]]`})
	out, err := c.Changes().QueryMulti(context.Background(), []string{"status:open", "status:merged"},
		ListOptions{Limit: 10, Start: 5, NoLimit: true, Options: []string{"LABELS"}})
	if err != nil {
		t.Fatal(err)
	}
	if len(out) != 2 || len(out[0]) != 1 || out[1][0].Number != 2 {
		t.Errorf("out=%+v", out)
	}
	if q := req.Query["q"]; len(q) != 2 {
		t.Errorf("q=%v, want 2 queries", q)
	}
	if req.Query.Get("n") != "10" || req.Query.Get("S") != "5" || !req.Query.Has("no-limit") {
		t.Errorf("paging params wrong: %q", req.RawQuery)
	}
}

func TestProjects_ListAll(t *testing.T) {
	var calls int
	c, _ := mockServerFunc(t, func(r *http.Request) mockResponse {
		calls++
		if s := r.URL.Query().Get("S"); s == "" || s == "0" {
			return mockResponse{JSON: `{"p1":{"id":"p1"},"p2":{"id":"p2"}}`} // full page (== limit) → more
		}
		return mockResponse{JSON: `{"p3":{"id":"p3"}}`} // short page → stop
	})
	all, err := c.Projects().ListAll(context.Background(), ProjectListOptions{Limit: 2})
	if err != nil {
		t.Fatal(err)
	}
	if len(all) != 3 || calls != 2 {
		t.Errorf("all=%d calls=%d", len(all), calls)
	}
}

func TestPagination_Errors(t *testing.T) {
	c, _ := mockServer(t, mockResponse{Status: http.StatusInternalServerError, Body: "boom"})
	ctx := context.Background()
	if _, err := c.Changes().QueryMulti(ctx, []string{"x"}, ListOptions{}); !errors.Is(err, ErrServer) {
		t.Errorf("QueryMulti: %v", err)
	}
	if _, err := c.Projects().ListAll(ctx, ProjectListOptions{}); !errors.Is(err, ErrServer) {
		t.Errorf("Projects.ListAll: %v", err)
	}
	if _, err := c.Groups().ListAll(ctx, GroupListOptions{}); !errors.Is(err, ErrServer) {
		t.Errorf("Groups.ListAll: %v", err)
	}
}

func TestGroups_ListAll(t *testing.T) {
	var calls int
	c, _ := mockServerFunc(t, func(r *http.Request) mockResponse {
		calls++
		if s := r.URL.Query().Get("S"); s == "" || s == "0" {
			return mockResponse{JSON: `{"g1":{"id":"g1"},"g2":{"id":"g2"}}`}
		}
		return mockResponse{JSON: `{"g3":{"id":"g3"}}`}
	})
	all, err := c.Groups().ListAll(context.Background(), GroupListOptions{Limit: 2})
	if err != nil {
		t.Fatal(err)
	}
	if len(all) != 3 || calls != 2 {
		t.Errorf("all=%d calls=%d", len(all), calls)
	}
}
