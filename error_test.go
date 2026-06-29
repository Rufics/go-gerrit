package gerrit

import (
	"errors"
	"net/http"
	"testing"
)

func TestAPIError_Error(t *testing.T) {
	tests := []struct {
		name string
		e    *APIError
		want string
	}{
		{
			name: "with body and method",
			e:    &APIError{Method: "GET", URL: "http://h/a/changes/1", StatusCode: 403, Status: "403 Forbidden", Body: "denied"},
			want: "gerrit: GET http://h/a/changes/1: 403 Forbidden: denied",
		},
		{
			name: "without body",
			e:    &APIError{StatusCode: 404, Status: "404 Not Found"},
			want: "gerrit: 404 Not Found",
		},
		{
			name: "with request id",
			e:    &APIError{StatusCode: 500, Status: "500", RequestID: "abc"},
			want: "gerrit: 500 (request-id: abc)",
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := tc.e.Error(); got != tc.want {
				t.Errorf("got %q, want %q", got, tc.want)
			}
		})
	}
}

func TestAPIError_IsSentinels(t *testing.T) {
	cases := []struct {
		code int
		is   error
		help func(error) bool
	}{
		{http.StatusBadRequest, ErrBadRequest, nil},
		{http.StatusUnauthorized, ErrUnauthorized, IsUnauthorized},
		{http.StatusForbidden, ErrForbidden, IsForbidden},
		{http.StatusNotFound, ErrNotFound, IsNotFound},
		{http.StatusConflict, ErrConflict, IsConflict},
		{http.StatusPreconditionFailed, ErrPreconditionFailed, IsPreconditionFailed},
		{http.StatusTooManyRequests, ErrRateLimited, IsRateLimited},
		{http.StatusServiceUnavailable, ErrServer, nil},
	}
	for _, tc := range cases {
		err := error(&APIError{StatusCode: tc.code})
		if !errors.Is(err, tc.is) {
			t.Errorf("status %d: errors.Is(%v) = false", tc.code, tc.is)
		}
		if tc.help != nil && !tc.help(err) {
			t.Errorf("status %d: helper returned false", tc.code)
		}
	}
	// A 404 must not match ErrForbidden.
	if errors.Is(error(&APIError{StatusCode: 404}), ErrForbidden) {
		t.Error("404 should not match ErrForbidden")
	}
}

func TestHTTPStatusAndAsAPIError(t *testing.T) {
	err := error(&APIError{StatusCode: 418})
	if got := HTTPStatus(err); got != 418 {
		t.Errorf("HTTPStatus = %d", got)
	}
	if _, ok := AsAPIError(err); !ok {
		t.Error("AsAPIError = false")
	}
	if HTTPStatus(errors.New("x")) != 0 {
		t.Error("HTTPStatus of non-APIError should be 0")
	}
}

func TestRedactHeadersAndURL(t *testing.T) {
	h := http.Header{"Authorization": {"Basic secret"}, "Cookie": {"s=1"}, "Content-Type": {"application/json"}}
	red := redactHeaders(h)
	if red.Get("Authorization") != "REDACTED" || red.Get("Cookie") != "REDACTED" {
		t.Errorf("sensitive headers not redacted: %v", red)
	}
	if red.Get("Content-Type") != "application/json" {
		t.Errorf("non-sensitive header altered: %v", red)
	}
	if got := redactURL("http://user:pass@host/a/x"); got != "http://redacted@host/a/x" {
		t.Errorf("redactURL = %q", got)
	}
}
