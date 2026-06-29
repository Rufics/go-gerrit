package gerrit

import (
	"net/url"
	"sort"
	"strconv"
	"strings"
)

// encodeID decodes a potentially URL-encoded identifier and re-encodes it
// cleanly to avoid double-encoding (e.g. "foo%2Fbar" -> "foo%2Fbar", not
// "foo%252Fbar"). Gerrit identifiers such as project names contain slashes that
// must be percent-encoded in the path.
func encodeID(id string) string {
	decoded, err := url.PathUnescape(id)
	if err != nil || decoded == "" {
		return url.PathEscape(id)
	}
	return url.PathEscape(decoded)
}

// encodeQuery renders url.Values the way Gerrit expects: keys are sorted for
// deterministic output, and a value of "" is emitted as a bare flag (e.g.
// "recursive") rather than "recursive=". Repeated values (such as o= options)
// are emitted once per value.
func encodeQuery(q url.Values) string {
	if len(q) == 0 {
		return ""
	}
	var b strings.Builder
	// Single key (the common case): no keys slice, no sort.
	if len(q) == 1 {
		for k, vs := range q {
			writeParam(&b, k, vs)
		}
		return b.String()
	}
	keys := make([]string, 0, len(q))
	for k := range q {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		writeParam(&b, k, q[k])
	}
	return b.String()
}

// writeParam appends one key's values to b in Gerrit form: a bare flag for an
// empty value, otherwise key=value, separated by '&'.
func writeParam(b *strings.Builder, key string, values []string) {
	ek := url.QueryEscape(key)
	for _, v := range values {
		if b.Len() > 0 {
			b.WriteByte('&')
		}
		b.WriteString(ek)
		if v != "" {
			b.WriteByte('=')
			b.WriteString(url.QueryEscape(v))
		}
	}
}

// listQuery builds the common Gerrit list/query parameters shared by changes,
// accounts, groups and projects: q (query), n (limit), S (start) and repeated
// o (options). Zero values are omitted.
func listQuery(query string, limit, start int, options ...string) url.Values {
	q := url.Values{}
	if query != "" {
		q.Set("q", query)
	}
	if limit > 0 {
		q.Set("n", strconv.Itoa(limit))
	}
	if start > 0 {
		q.Set("S", strconv.Itoa(start))
	}
	for _, o := range options {
		if o != "" {
			q.Add("o", o)
		}
	}
	return q
}

// boolFlag adds a bare flag to q when v is true.
func boolFlag(q url.Values, name string, v bool) {
	if v {
		q.Set(name, "")
	}
}

// itoa is a small alias for strconv.Itoa used when building paths.
func itoa(n int) string { return strconv.Itoa(n) }
