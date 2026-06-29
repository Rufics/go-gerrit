package gerrit

import (
	"context"
	"errors"
	"io"
	"math"
	"math/rand"
	"net"
	"net/http"
	"net/url"
	"strconv"
	"syscall"
	"time"
)

// RetryPolicy controls automatic retries. The zero value disables retries
// (MaxAttempts <= 1). Use WithRetry to override; DefaultRetryPolicy is applied
// unless the caller opts out.
type RetryPolicy struct {
	// MaxAttempts is the total number of attempts including the first. Values
	// <= 1 disable retrying.
	MaxAttempts int
	// BaseDelay is the initial backoff before the second attempt.
	BaseDelay time.Duration
	// MaxDelay caps the exponential backoff.
	MaxDelay time.Duration
	// RetryableStatus lists HTTP status codes that trigger a retry. When nil,
	// defaultRetryableStatus is used.
	RetryableStatus []int
	// RespectRetryAfter honours a Retry-After response header when present.
	RespectRetryAfter bool
}

// defaultRetryableStatus are transient server-side conditions safe to retry.
var defaultRetryableStatus = []int{
	http.StatusTooManyRequests,    // 429
	http.StatusBadGateway,         // 502
	http.StatusServiceUnavailable, // 503
	http.StatusGatewayTimeout,     // 504
}

// DefaultRetryPolicy is a sensible production default: a handful of attempts
// with jittered exponential backoff, honouring Retry-After.
func DefaultRetryPolicy() RetryPolicy {
	return RetryPolicy{
		MaxAttempts:       4,
		BaseDelay:         200 * time.Millisecond,
		MaxDelay:          5 * time.Second,
		RetryableStatus:   defaultRetryableStatus,
		RespectRetryAfter: true,
	}
}

func (p RetryPolicy) maxAttempts() int {
	if p.MaxAttempts < 1 {
		return 1
	}
	return p.MaxAttempts
}

func (p RetryPolicy) statusRetryable(code int) bool {
	list := p.RetryableStatus
	if list == nil {
		list = defaultRetryableStatus
	}
	for _, c := range list {
		if c == code {
			return true
		}
	}
	return false
}

// backoff returns the delay before the next attempt. attempt is 0-based for the
// first retry. A positive retryAfter (from a Retry-After header) takes
// precedence over the computed backoff.
func (p RetryPolicy) backoff(attempt int, retryAfter time.Duration) time.Duration {
	if p.RespectRetryAfter && retryAfter > 0 {
		if p.MaxDelay > 0 && retryAfter > p.MaxDelay {
			return p.MaxDelay
		}
		return retryAfter
	}
	base := p.BaseDelay
	if base <= 0 {
		base = 200 * time.Millisecond
	}
	d := float64(base) * math.Pow(2, float64(attempt))
	if limit := float64(p.MaxDelay); limit > 0 && d > limit {
		d = limit
	}
	// Full jitter: pick uniformly in [0, d) to avoid thundering herds.
	return time.Duration(rand.Float64() * d)
}

// methodIsIdempotent reports whether an HTTP method is safe to retry after a
// response (or post-send error) was observed.
func methodIsIdempotent(method string) bool {
	switch method {
	case http.MethodGet, http.MethodHead, http.MethodPut, http.MethodDelete, http.MethodOptions:
		return true
	default:
		return false
	}
}

// isRetryableNetErr reports whether a transport-level error is transient.
// Context cancellation/deadline are never retryable.
func isRetryableNetErr(err error) bool {
	if err == nil {
		return false
	}
	if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
		return false
	}
	var ue *url.Error
	if errors.As(err, &ue) {
		return isRetryableNetErr(ue.Err)
	}
	var netErr net.Error
	if errors.As(err, &netErr) && netErr.Timeout() {
		return true
	}
	if errors.Is(err, io.EOF) || errors.Is(err, io.ErrUnexpectedEOF) {
		return true
	}
	if errors.Is(err, syscall.ECONNRESET) ||
		errors.Is(err, syscall.ECONNREFUSED) ||
		errors.Is(err, syscall.ECONNABORTED) ||
		errors.Is(err, syscall.EPIPE) {
		return true
	}
	return false
}

// isDialError reports whether err occurred while establishing the connection,
// which means the request never reached the server and is safe to retry even
// for non-idempotent methods.
func isDialError(err error) bool {
	var oe *net.OpError
	if errors.As(err, &oe) {
		return oe.Op == "dial"
	}
	return false
}

// parseRetryAfter interprets a Retry-After header value, which is either an
// integer number of seconds or an HTTP date.
func parseRetryAfter(v string, now time.Time) time.Duration {
	if v == "" {
		return 0
	}
	if secs, err := strconv.Atoi(v); err == nil {
		if secs < 0 {
			return 0
		}
		return time.Duration(secs) * time.Second
	}
	if t, err := http.ParseTime(v); err == nil {
		if d := t.Sub(now); d > 0 {
			return d
		}
	}
	return 0
}
