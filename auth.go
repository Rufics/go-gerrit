package gerrit

import (
	"encoding/base64"
	"fmt"
	"net/http"
)

// Authenticator applies credentials to outgoing requests. Implementations must
// be safe for concurrent use and must not log or otherwise leak the credential.
//
// The built-in BasicAuth and TokenAuth carry a fixed credential and are resolved
// once at client construction (see New). A custom Authenticator supplied via
// WithAuth has Apply called on every request, so it may source/refresh dynamic
// credentials (e.g. an OAuth bearer token for an SSO-fronted Gerrit).
type Authenticator interface {
	// Apply attaches credentials to req.
	Apply(req *http.Request) error
	// NeedsAuthPrefix reports whether requests must target Gerrit's
	// authenticated endpoint namespace ("/a/..."). Anonymous access returns
	// false; every credentialed scheme returns true.
	NeedsAuthPrefix() bool
}

// anonymousAuth performs no authentication and targets the public endpoints.
type anonymousAuth struct{}

func (anonymousAuth) Apply(*http.Request) error { return nil }
func (anonymousAuth) NeedsAuthPrefix() bool     { return false }

// Anonymous returns an Authenticator that sends no credentials. It is the
// default when no auth option is supplied.
func Anonymous() Authenticator { return anonymousAuth{} }

// BasicAuth authenticates with HTTP Basic credentials over Gerrit's "/a/"
// endpoint namespace — Gerrit's primary documented REST authentication method.
// Password is the account's HTTP/authentication token from the settings page,
// not the web password.
type BasicAuth struct {
	Username string
	Password string
}

func (b BasicAuth) Apply(req *http.Request) error {
	if b.Username == "" {
		return fmt.Errorf("gerrit: basic auth requires a username")
	}
	req.SetBasicAuth(b.Username, b.Password)
	return nil
}

func (BasicAuth) NeedsAuthPrefix() bool { return true }

// basicCredential returns the value of an "Authorization: Basic" header.
func basicCredential(username, password string) string {
	return base64.StdEncoding.EncodeToString([]byte(username + ":" + password))
}

// TokenAuth authenticates with Gerrit's documented "access_token" query
// parameter, sent on the request URL over the "/a/" namespace.
type TokenAuth struct {
	Token string
}

func (a TokenAuth) Apply(req *http.Request) error {
	if a.Token == "" {
		return fmt.Errorf("gerrit: access token must not be empty")
	}
	q := req.URL.Query()
	q.Set("access_token", a.Token)
	req.URL.RawQuery = q.Encode()
	return nil
}

func (TokenAuth) NeedsAuthPrefix() bool { return true }
