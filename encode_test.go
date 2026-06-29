package gerrit

import (
	"net/url"
	"testing"
)

func TestEncodeID(t *testing.T) {
	tests := []struct {
		in, want string
	}{
		{"foo/bar", "foo%2Fbar"},
		{"foo%2Fbar", "foo%2Fbar"}, // decode then re-encode is stable
		{"%ZZ", "%25ZZ"},           // invalid escape: escape the raw input
		{"", ""},
		{"simple", "simple"},
	}
	for _, tc := range tests {
		if got := encodeID(tc.in); got != tc.want {
			t.Errorf("encodeID(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
}

func TestEncodeQuery_BareFlagsAndSorting(t *testing.T) {
	q := url.Values{}
	q.Set("type", "ALL")
	q.Set("recursive", "") // bare flag
	q.Add("o", "DETAILS")
	q.Add("o", "ALL_EMAILS")
	got := encodeQuery(q)
	// keys sorted: o, recursive, type
	want := "o=DETAILS&o=ALL_EMAILS&recursive&type=ALL"
	if got != want {
		t.Errorf("encodeQuery = %q, want %q", got, want)
	}
}

func TestEncodeQuery_Empty(t *testing.T) {
	if got := encodeQuery(url.Values{}); got != "" {
		t.Errorf("encodeQuery(empty) = %q", got)
	}
}

func TestListQuery(t *testing.T) {
	q := listQuery("status:open", 50, 100, "CURRENT_REVISION", "LABELS")
	if q.Get("q") != "status:open" || q.Get("n") != "50" || q.Get("S") != "100" {
		t.Errorf("listQuery base params wrong: %v", q)
	}
	if opts := q["o"]; len(opts) != 2 || opts[0] != "CURRENT_REVISION" {
		t.Errorf("listQuery options wrong: %v", opts)
	}
}
