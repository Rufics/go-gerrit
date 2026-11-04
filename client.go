package gerrit

import (
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// Version is the client library version, reported in the default User-Agent.
const Version = "0.2.0"

// Client is a production-grade Gerrit REST API client. It is safe for
// concurrent use by multiple goroutines.
//
// Create one with New, then reach the REST resources through the service
// accessors: Access, Accounts, Changes, Config, Groups, Plugins, Projects and
// Documentation. Every call takes a context.Context for cancellation and
// deadlines.
type Client struct {
	baseURL    string
	urlPrefix  string // baseURL [+ "/a"]; request URL base, resolved once at New
	httpClient *http.Client
	auth       Authenticator

	// Auth resolved once at construction so per-request work is minimal.
	authHeader  string // precomputed "Authorization: Basic ..." value; "" if none/dynamic
	authQuery   string // precomputed "access_token=..." query fragment; "" if none
	authDynamic bool   // true => call auth.Apply(req) per request (custom Authenticator)

	retry     RetryPolicy
	limiter   *rateLimiter
	logger    *slog.Logger
	observer  Observer
	userAgent string

	maxRespBytes int64
	timeout      time.Duration // per-attempt deadline for buffered calls; 0 disables
	requestID    func() string

	access        *AccessService
	accounts      *AccountsService
	changes       *ChangesService
	config        *ConfigService
	groups        *GroupsService
	plugins       *PluginsService
	projects      *ProjectsService
	documentation *DocumentationService
}

// Service definitions. Methods live in the per-resource files.

// AccessService exposes the /access/ endpoints.
type AccessService struct{ client *Client }

// AccountsService exposes the /accounts/ endpoints.
type AccountsService struct{ client *Client }

// ChangesService exposes the /changes/ endpoints.
type ChangesService struct{ client *Client }

// ConfigService exposes the /config/ server endpoints.
type ConfigService struct{ client *Client }

// GroupsService exposes the /groups/ endpoints.
type GroupsService struct{ client *Client }

// PluginsService exposes the /plugins/ endpoints.
type PluginsService struct{ client *Client }

// ProjectsService exposes the /projects/ endpoints (and sub-resources).
type ProjectsService struct{ client *Client }

// DocumentationService exposes the /Documentation/ search endpoint.
type DocumentationService struct{ client *Client }

// New creates a Client for the Gerrit instance at baseURL (e.g.
// "https://gerrit.example.com"). Without auth options the client makes
// anonymous, read-only requests.
func New(baseURL string, opts ...Option) (*Client, error) {
	if strings.TrimSpace(baseURL) == "" {
		return nil, errors.New("gerrit: empty base URL")
	}
	u, err := url.Parse(strings.TrimRight(strings.TrimSpace(baseURL), "/"))
	if err != nil {
		return nil, fmt.Errorf("gerrit: invalid base URL %q: %w", baseURL, err)
	}
	if u.Scheme == "" || u.Host == "" {
		return nil, fmt.Errorf("gerrit: base URL %q must include scheme and host", baseURL)
	}

	o := defaultOptions()
	for _, opt := range opts {
		if opt == nil {
			continue
		}
		if err := opt(o); err != nil {
			return nil, err
		}
	}

	httpClient := o.buildHTTPClient()

	c := &Client{
		baseURL:      strings.TrimRight(u.String(), "/"),
		httpClient:   httpClient,
		auth:         o.auth,
		retry:        o.retry,
		limiter:      o.limiter(),
		logger:       o.logger,
		observer:     o.observer,
		userAgent:    o.userAgent,
		maxRespBytes: o.maxRespBytes,
		timeout:      o.timeout,
		requestID:    o.reqIDFunc,
	}
	c.access = &AccessService{c}
	c.accounts = &AccountsService{c}
	c.changes = &ChangesService{c}
	c.config = &ConfigService{c}
	c.groups = &GroupsService{c}
	c.plugins = &PluginsService{c}
	c.projects = &ProjectsService{c}
	c.documentation = &DocumentationService{c}

	// Resolve the URL prefix and static credentials once: the /a/ decision and a
	// Basic credential's base64 never change for the client's lifetime.
	c.urlPrefix = c.baseURL
	if o.auth.NeedsAuthPrefix() {
		c.urlPrefix += "/a"
	}
	switch a := o.auth.(type) {
	case anonymousAuth:
		// no credentials to attach
	case BasicAuth:
		if a.Username == "" {
			return nil, fmt.Errorf("gerrit: basic auth requires a username")
		}
		c.authHeader = "Basic " + basicCredential(a.Username, a.Password)
	case TokenAuth:
		if a.Token == "" {
			return nil, fmt.Errorf("gerrit: access token must not be empty")
		}
		c.authQuery = "access_token=" + url.QueryEscape(a.Token)
	default:
		c.authDynamic = true // custom Authenticator: applied per request
	}

	if o.insecureSkipVerify {
		c.warnInsecure()
	}
	return c, nil
}

// BaseURL returns the normalized base URL the client targets.
func (c *Client) BaseURL() string { return c.baseURL }

// HTTPClient returns the underlying *http.Client (for advanced inspection).
func (c *Client) HTTPClient() *http.Client { return c.httpClient }

// Access returns the access-rights service.
func (c *Client) Access() *AccessService { return c.access }

// Accounts returns the accounts service.
func (c *Client) Accounts() *AccountsService { return c.accounts }

// Changes returns the changes service.
func (c *Client) Changes() *ChangesService { return c.changes }

// Config returns the server configuration service.
func (c *Client) Config() *ConfigService { return c.config }

// Groups returns the groups service.
func (c *Client) Groups() *GroupsService { return c.groups }

// Plugins returns the plugins service.
func (c *Client) Plugins() *PluginsService { return c.plugins }

// Projects returns the projects service.
func (c *Client) Projects() *ProjectsService { return c.projects }

// Documentation returns the documentation-search service.
func (c *Client) Documentation() *DocumentationService { return c.documentation }

// resolveURL builds the absolute request URL and its redacted twin. The "/a/"
// authenticated-endpoint prefix is already baked into urlPrefix at New time.
// The path is expected to be percent-escaped; the query uses Gerrit's bare-flag
// convention. Every request asks for compact JSON (pp=0). When token auth is
// configured the precomputed access_token fragment is appended to full only:
// redacted is the form that may reach logs, observers and errors.
func (c *Client) resolveURL(path string, query url.Values) (full, redacted string) {
	p := strings.TrimLeft(path, "/")
	enc := encodeQuery(query)

	var b strings.Builder
	b.Grow(len(c.urlPrefix) + 1 + len(p) + len(enc) + len(c.authQuery) + 8)
	b.WriteString(c.urlPrefix)
	b.WriteByte('/')
	b.WriteString(p)

	sep := byte('?')
	if enc != "" {
		b.WriteByte(sep)
		b.WriteString(enc)
		sep = '&'
	}
	b.WriteByte(sep)
	b.WriteString("pp=0") // compact JSON: smaller responses
	// Defence in depth: a caller-supplied query (or a pre-encoded path) may
	// itself carry a credential-looking parameter.
	redacted = redactURL(b.String())
	if c.authQuery != "" {
		b.WriteByte('&')
		b.WriteString(c.authQuery)
	}
	return b.String(), redacted
}

func (c *Client) warnInsecure() {
	l := c.logger
	if l == nil {
		l = slog.Default()
	}
	l.Warn("gerrit: TLS certificate verification is DISABLED (InsecureSkipVerify); do not use in production",
		"base_url", c.baseURL)
}
