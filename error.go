package gerrit

import (
	"errors"
	"net/http"
	"strconv"
	"strings"
)

// Sentinel errors. They are matched through APIError.Is, so callers can use
// errors.Is(err, gerrit.ErrNotFound) regardless of how the error is wrapped.
var (
	// ErrBadRequest is returned for HTTP 400.
	ErrBadRequest = errors.New("gerrit: bad request")
	// ErrUnauthorized is returned for HTTP 401.
	ErrUnauthorized = errors.New("gerrit: unauthorized")
	// ErrForbidden is returned for HTTP 403.
	ErrForbidden = errors.New("gerrit: forbidden")
	// ErrNotFound is returned for HTTP 404.
	ErrNotFound = errors.New("gerrit: not found")
	// ErrConflict is returned for HTTP 409.
	ErrConflict = errors.New("gerrit: conflict")
	// ErrPreconditionFailed is returned for HTTP 412 (e.g. stale ETag / revision).
	ErrPreconditionFailed = errors.New("gerrit: precondition failed")
	// ErrRateLimited is returned for HTTP 429.
	ErrRateLimited = errors.New("gerrit: rate limited")
	// ErrServer is returned for any HTTP 5xx.
	ErrServer = errors.New("gerrit: server error")
)

// APIError is returned when the Gerrit server responds with HTTP >= 400.
//
// The StatusCode, Status and Body fields are preserved from earlier versions of
// this package for backwards compatibility; Method, URL, Message, RequestID and
// Header add context useful in production diagnostics. Sensitive request headers
// are never stored here.
type APIError struct {
	Method     string      // HTTP method of the failed request
	URL        string      // request URL (credentials never included)
	StatusCode int         // HTTP status code, e.g. 404
	Status     string      // HTTP status line, e.g. "404 Not Found"
	Body       string      // response body (truncated to the client's max read size)
	Message    string      // server-provided message, when distinguishable from Body
	RequestID  string      // value of the request correlation id, when set
	Header     http.Header // selected, redacted response headers
}

func (e *APIError) Error() string {
	msg := strings.TrimSpace(e.Message)
	if msg == "" {
		msg = strings.TrimSpace(e.Body)
	}
	var b strings.Builder
	b.WriteString("gerrit: ")
	if e.Method != "" && e.URL != "" {
		b.WriteString(e.Method)
		b.WriteByte(' ')
		b.WriteString(e.URL)
		b.WriteString(": ")
	}
	if e.Status != "" {
		b.WriteString(e.Status)
	} else {
		b.WriteString("HTTP ")
		b.WriteString(strconv.Itoa(e.StatusCode))
	}
	if msg != "" {
		b.WriteString(": ")
		b.WriteString(msg)
	}
	if e.RequestID != "" {
		b.WriteString(" (request-id: ")
		b.WriteString(e.RequestID)
		b.WriteByte(')')
	}
	return b.String()
}

// Is maps the HTTP status code onto the package sentinel errors so callers can
// use errors.Is(err, gerrit.ErrNotFound) and similar.
func (e *APIError) Is(target error) bool {
	switch target {
	case ErrBadRequest:
		return e.StatusCode == http.StatusBadRequest
	case ErrUnauthorized:
		return e.StatusCode == http.StatusUnauthorized
	case ErrForbidden:
		return e.StatusCode == http.StatusForbidden
	case ErrNotFound:
		return e.StatusCode == http.StatusNotFound
	case ErrConflict:
		return e.StatusCode == http.StatusConflict
	case ErrPreconditionFailed:
		return e.StatusCode == http.StatusPreconditionFailed
	case ErrRateLimited:
		return e.StatusCode == http.StatusTooManyRequests
	case ErrServer:
		return e.StatusCode >= 500
	}
	return false
}

// AsAPIError extracts an *APIError from err, if present.
func AsAPIError(err error) (*APIError, bool) {
	var e *APIError
	if errors.As(err, &e) {
		return e, true
	}
	return nil, false
}

// HTTPStatus returns the HTTP status code carried by err, or 0 if err is not an
// *APIError.
func HTTPStatus(err error) int {
	if e, ok := AsAPIError(err); ok {
		return e.StatusCode
	}
	return 0
}

// IsNotFound reports whether err represents an HTTP 404 response.
func IsNotFound(err error) bool { return errors.Is(err, ErrNotFound) }

// IsUnauthorized reports whether err represents an HTTP 401 response.
func IsUnauthorized(err error) bool { return errors.Is(err, ErrUnauthorized) }

// IsForbidden reports whether err represents an HTTP 403 response.
func IsForbidden(err error) bool { return errors.Is(err, ErrForbidden) }

// IsConflict reports whether err represents an HTTP 409 response.
func IsConflict(err error) bool { return errors.Is(err, ErrConflict) }

// IsPreconditionFailed reports whether err represents an HTTP 412 response.
func IsPreconditionFailed(err error) bool { return errors.Is(err, ErrPreconditionFailed) }

// IsRateLimited reports whether err represents an HTTP 429 response.
func IsRateLimited(err error) bool { return errors.Is(err, ErrRateLimited) }
