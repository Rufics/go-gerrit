package gerrit

import (
	"net/http"
	"net/url"
	"strings"
	"time"
)

// RequestInfo describes an outgoing request, passed to Observer.OnRequest.
type RequestInfo struct {
	Method  string
	URL     string // redacted: no credentials
	Attempt int    // 1-based attempt number
}

// ResponseInfo describes a completed request/response, passed to
// Observer.OnResponse. Err is non-nil for transport-level failures.
type ResponseInfo struct {
	Method     string
	URL        string
	Attempt    int
	StatusCode int
	Duration   time.Duration
	Err        error
}

// RetryInfo describes a scheduled retry, passed to Observer.OnRetry.
type RetryInfo struct {
	Method     string
	URL        string
	Attempt    int           // attempt that just failed (1-based)
	StatusCode int           // 0 for transport errors
	Delay      time.Duration // backoff before the next attempt
	Err        error         // transport error, if any
}

// Observer receives request lifecycle events. It lets callers bridge to metrics
// and tracing systems (Prometheus, OpenTelemetry, …) without this package
// taking a hard dependency on them. All methods must be safe for concurrent use
// and should not block.
type Observer interface {
	OnRequest(RequestInfo)
	OnResponse(ResponseInfo)
	OnRetry(RetryInfo)
}

// ObserverFuncs adapts individual functions to the Observer interface. Nil
// fields are ignored. The zero value is a valid no-op Observer (the package
// default).
type ObserverFuncs struct {
	Request  func(RequestInfo)
	Response func(ResponseInfo)
	Retry    func(RetryInfo)
}

func (o ObserverFuncs) OnRequest(i RequestInfo) {
	if o.Request != nil {
		o.Request(i)
	}
}

func (o ObserverFuncs) OnResponse(i ResponseInfo) {
	if o.Response != nil {
		o.Response(i)
	}
}

func (o ObserverFuncs) OnRetry(i RetryInfo) {
	if o.Retry != nil {
		o.Retry(i)
	}
}

// sensitiveHeaders are never logged or stored in errors.
var sensitiveHeaders = map[string]struct{}{
	"authorization":       {},
	"proxy-authorization": {},
	"cookie":              {},
	"set-cookie":          {},
}

func isSensitiveHeader(name string) bool {
	_, ok := sensitiveHeaders[strings.ToLower(name)]
	return ok
}

// redactHeaders returns a copy of h with sensitive header values masked.
func redactHeaders(h http.Header) http.Header {
	if len(h) == 0 {
		return nil
	}
	out := make(http.Header, len(h))
	for k, vs := range h {
		if isSensitiveHeader(k) {
			out[k] = []string{"REDACTED"}
			continue
		}
		cp := make([]string, len(vs))
		copy(cp, vs)
		out[k] = cp
	}
	return out
}

// sensitiveQueryParams are query parameters whose values are masked in logs
// and errors. Gerrit's access_token rides in the query string.
var sensitiveQueryParams = map[string]struct{}{
	"access_token": {},
	"token":        {},
	"password":     {},
}

// redactURL masks credentials in a URL string so they never appear in logs or
// errors: the userinfo component and the values of sensitive query parameters.
// URLs that cannot carry either (no '@' and no sensitive key) are returned
// without paying for a url.Parse. Invalid URLs are returned unchanged.
func redactURL(raw string) string {
	// "token=" also covers "access_token=".
	if !strings.Contains(raw, "@") && !strings.Contains(raw, "token=") && !strings.Contains(raw, "password=") {
		return raw
	}
	u, err := url.Parse(raw)
	if err != nil {
		return raw
	}
	if u.User != nil {
		u.User = url.User("redacted")
	}
	if u.RawQuery != "" {
		u.RawQuery = redactQuery(u.RawQuery)
	}
	return u.String()
}

// redactQuery masks sensitive parameter values in a raw query string while
// preserving the order and the bare-flag form of the other parameters.
func redactQuery(rawQuery string) string {
	parts := strings.Split(rawQuery, "&")
	for i, part := range parts {
		key := part
		if eq := strings.IndexByte(part, '='); eq >= 0 {
			key = part[:eq]
		} else {
			continue // bare flag: nothing to hide
		}
		if _, ok := sensitiveQueryParams[key]; ok {
			parts[i] = key + "=REDACTED"
		}
	}
	return strings.Join(parts, "&")
}
