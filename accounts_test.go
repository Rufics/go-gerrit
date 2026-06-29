package gerrit

import (
	"context"
	"net/http"
	"testing"
)

func TestAccountCapabilities_Has(t *testing.T) {
	tests := []struct {
		name string
		caps AccountCapabilities
		key  string
		want bool
	}{
		{"bool true", AccountCapabilities{"cap": true}, "cap", true},
		{"bool false", AccountCapabilities{"cap": false}, "cap", false},
		{"string true", AccountCapabilities{"cap": "true"}, "cap", true},
		{"string yes", AccountCapabilities{"cap": "yes"}, "cap", true},
		{"string 1", AccountCapabilities{"cap": "1"}, "cap", true},
		{"string TRUE", AccountCapabilities{"cap": "TRUE"}, "cap", true},
		{"string false", AccountCapabilities{"cap": "false"}, "cap", false},
		{"range object present", AccountCapabilities{"queryLimit": map[string]any{"min": 0, "max": 500}}, "queryLimit", true},
		{"missing", AccountCapabilities{}, "cap", false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := tc.caps.Has(tc.key); got != tc.want {
				t.Errorf("Has(%q) = %v, want %v", tc.key, got, tc.want)
			}
		})
	}
}

func TestAccounts_GetSelf(t *testing.T) {
	c, req := mockServer(t, mockResponse{JSON: `{"_account_id":1000,"username":"bot"}`}, WithBasicAuth("u", "p"))
	acc, err := c.Accounts().GetSelf(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if req.Path != "/a/accounts/self" {
		t.Errorf("path = %q", req.Path)
	}
	if acc.AccountID != 1000 || acc.Username != "bot" {
		t.Errorf("acc = %+v", acc)
	}
}

func TestAccounts_GetCapabilitiesQuery(t *testing.T) {
	c, req := mockServer(t, mockResponse{JSON: `{"cap1":true,"cap2":false}`})
	caps, err := c.Accounts().GetCapabilities(context.Background(), "cap1", "cap2")
	if err != nil {
		t.Fatal(err)
	}
	if got := req.Query["q"]; len(got) != 2 || got[0] != "cap1" || got[1] != "cap2" {
		t.Errorf("q = %v, want [cap1 cap2]", got)
	}
	if !caps.Has("cap1") || caps.Has("cap2") {
		t.Errorf("caps = %v", caps)
	}
}

func TestAccounts_HasCapability(t *testing.T) {
	c, _ := mockServer(t, mockResponse{JSON: `{"viewAccess":true}`})
	ok, err := c.Accounts().HasCapability(context.Background(), "viewAccess")
	if err != nil || !ok {
		t.Fatalf("ok=%v err=%v", ok, err)
	}
	if _, err := c.Accounts().HasCapability(context.Background(), ""); err == nil {
		t.Error("expected error for empty capability")
	}
}

func TestAccounts_QueryAllPaginates(t *testing.T) {
	var calls int
	c, _ := mockServerFunc(t, func(r *http.Request) mockResponse {
		calls++
		if s := r.URL.Query().Get("S"); s == "" || s == "0" {
			return mockResponse{JSON: `[{"_account_id":1},{"_account_id":2,"_more_accounts":true}]`}
		}
		return mockResponse{JSON: `[{"_account_id":3}]`}
	})
	accts, err := c.Accounts().QueryAll(context.Background(), "is:active", "DETAILS")
	if err != nil {
		t.Fatal(err)
	}
	if len(accts) != 3 {
		t.Errorf("got %d accounts, want 3", len(accts))
	}
	if calls != 2 {
		t.Errorf("calls = %d, want 2", calls)
	}
	if accts[1].MoreAccounts {
		t.Error("_more_accounts marker should be cleared")
	}
}

func TestAccounts_ListGroups(t *testing.T) {
	c, req := mockServer(t, mockResponse{JSON: `[{"id":"abc","name":"Administrators"}]`})
	groups, err := c.Accounts().ListGroups(context.Background(), "1000")
	if err != nil {
		t.Fatal(err)
	}
	if req.Path != "/accounts/1000/groups/" {
		t.Errorf("path = %q", req.Path)
	}
	if len(groups) != 1 || groups[0].Name != "Administrators" {
		t.Errorf("groups = %+v", groups)
	}
}
