package gerrit

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"testing"
)

func TestChanges_QueryBuildsParams(t *testing.T) {
	c, req := mockServer(t, mockResponse{JSON: `[{"id":"p~main~I1","_number":1,"subject":"s"}]`})
	out, err := c.Changes().Query(context.Background(), ChangeQueryOptions{Query: "status:open", Limit: 25, Options: []string{"CURRENT_REVISION"}})
	if err != nil {
		t.Fatal(err)
	}
	if req.Query.Get("q") != "status:open" || req.Query.Get("n") != "25" {
		t.Errorf("query = %q", req.RawQuery)
	}
	if opts := req.Query["o"]; len(opts) != 1 || opts[0] != "CURRENT_REVISION" {
		t.Errorf("o = %v", opts)
	}
	if len(out) != 1 || out[0].Number != 1 {
		t.Errorf("out = %+v", out)
	}
}

func TestChanges_GetWithOptions(t *testing.T) {
	c, req := mockServer(t, mockResponse{JSON: `{"id":"p~main~I1","_number":123,"status":"NEW"}`})
	ch, err := c.Changes().Get(context.Background(), "123", "LABELS", "MESSAGES")
	if err != nil {
		t.Fatal(err)
	}
	if req.Path != "/changes/123" {
		t.Errorf("path = %q", req.Path)
	}
	if opts := req.Query["o"]; len(opts) != 2 {
		t.Errorf("o = %v", opts)
	}
	if ch.Number != 123 || ch.Status != "NEW" {
		t.Errorf("ch = %+v", ch)
	}
}

func TestChanges_Create(t *testing.T) {
	c, req := mockServer(t, mockResponse{Status: http.StatusCreated, JSON: `{"id":"p~main~I1","_number":7}`})
	ch, err := c.Changes().Create(context.Background(), ChangeInput{Project: "p", Branch: "main", Subject: "hi"})
	if err != nil {
		t.Fatal(err)
	}
	if req.Method != http.MethodPost || req.Path != "/changes/" {
		t.Errorf("%s %s", req.Method, req.Path)
	}
	var in ChangeInput
	if err := json.Unmarshal(req.Body, &in); err != nil {
		t.Fatal(err)
	}
	if in.Project != "p" || in.Subject != "hi" {
		t.Errorf("input = %+v", in)
	}
	if ch.Number != 7 {
		t.Errorf("number = %d", ch.Number)
	}
}

func TestChanges_SetReview(t *testing.T) {
	c, req := mockServer(t, mockResponse{JSON: `{"labels":{"Code-Review":2}}`})
	res, err := c.Changes().SetReview(context.Background(), "c1", "current", ReviewInput{
		Message: "lgtm",
		Labels:  map[string]int{"Code-Review": 2},
	})
	if err != nil {
		t.Fatal(err)
	}
	if req.Method != http.MethodPost || req.Path != "/changes/c1/revisions/current/review" {
		t.Errorf("%s %s", req.Method, req.Path)
	}
	var in ReviewInput
	if err := json.Unmarshal(req.Body, &in); err != nil {
		t.Fatal(err)
	}
	if in.Labels["Code-Review"] != 2 || in.Message != "lgtm" {
		t.Errorf("review input = %+v", in)
	}
	if res.Labels["Code-Review"] != 2 {
		t.Errorf("res = %+v", res)
	}
}

func TestChanges_AbandonPostsAction(t *testing.T) {
	c, req := mockServer(t, mockResponse{JSON: `{"id":"p~main~I1","status":"ABANDONED"}`})
	ch, err := c.Changes().Abandon(context.Background(), "c1", AbandonInput{Message: "obsolete"})
	if err != nil {
		t.Fatal(err)
	}
	if req.Method != http.MethodPost || !strings.HasSuffix(req.Path, "/abandon") {
		t.Errorf("%s %s", req.Method, req.Path)
	}
	if ch.Status != "ABANDONED" {
		t.Errorf("status = %q", ch.Status)
	}
}

func TestChanges_GetEdit(t *testing.T) {
	t.Run("with edit", func(t *testing.T) {
		c, _ := mockServer(t, mockResponse{JSON: `{"ref":"refs/users/01/1/edit","base_revision":"abc"}`})
		ed, err := c.Changes().GetEdit(context.Background(), "1")
		if err != nil {
			t.Fatal(err)
		}
		if ed == nil || ed.Ref == "" {
			t.Errorf("edit = %+v", ed)
		}
	})
	t.Run("no edit (204)", func(t *testing.T) {
		c, _ := mockServer(t, mockResponse{Status: http.StatusNoContent})
		ed, err := c.Changes().GetEdit(context.Background(), "1")
		if err != nil || ed != nil {
			t.Errorf("ed=%v err=%v", ed, err)
		}
	})
	t.Run("decode error", func(t *testing.T) {
		c, _ := mockServer(t, mockResponse{JSON: `not-json`})
		if _, err := c.Changes().GetEdit(context.Background(), "1"); err == nil {
			t.Fatal("expected decode error")
		}
	})
}

func TestChanges_QueryAllPaginates(t *testing.T) {
	var calls int
	c, _ := mockServerFunc(t, func(r *http.Request) mockResponse {
		calls++
		if s := r.URL.Query().Get("S"); s == "" || s == "0" {
			return mockResponse{JSON: `[{"id":"a","_number":1},{"id":"b","_number":2,"_more_changes":true}]`}
		}
		return mockResponse{JSON: `[{"id":"c","_number":3}]`}
	})
	out, err := c.Changes().QueryAll(context.Background(), "status:open")
	if err != nil {
		t.Fatal(err)
	}
	if len(out) != 3 || calls != 2 {
		t.Errorf("got %d changes in %d calls", len(out), calls)
	}
}
