package gerrit

import (
	"crypto/tls"
	"crypto/x509"
	"errors"
	"log/slog"
	"net/http"
	"time"
)

// Option configures a Client. Options are applied by New in order.
type Option func(*options) error

// options accumulates configuration before the Client and its transport are
// built.
type options struct {
	httpClient *http.Client
	transport  http.RoundTripper

	tlsConfig          *tls.Config
	clientCerts        []tls.Certificate
	rootCAs            *x509.CertPool
	insecureSkipVerify bool

	auth     Authenticator
	retry    RetryPolicy
	rps      float64
	burst    int
	logger   *slog.Logger
	observer Observer

	userAgent    string
	timeout      time.Duration
	maxRespBytes int64
	reqIDFunc    func() string
}

func defaultOptions() *options {
	return &options{
		auth:         Anonymous(),
		retry:        DefaultRetryPolicy(),
		observer:     ObserverFuncs{},
		userAgent:    defaultUserAgent,
		timeout:      30 * time.Second,
		maxRespBytes: defaultMaxResponseBytes,
		reqIDFunc:    defaultRequestID,
	}
}

func (o *options) limiter() *rateLimiter { return newRateLimiter(o.rps, o.burst) }

func (o *options) buildTLSConfig() *tls.Config {
	if o.tlsConfig == nil && len(o.clientCerts) == 0 && o.rootCAs == nil && !o.insecureSkipVerify {
		// No TLS customisation: still enforce a safe minimum version.
		return &tls.Config{MinVersion: tls.VersionTLS12}
	}
	var cfg *tls.Config
	if o.tlsConfig != nil {
		cfg = o.tlsConfig.Clone()
	} else {
		cfg = &tls.Config{}
	}
	if cfg.MinVersion == 0 {
		cfg.MinVersion = tls.VersionTLS12
	}
	if len(o.clientCerts) > 0 {
		cfg.Certificates = append(cfg.Certificates, o.clientCerts...)
	}
	if o.rootCAs != nil {
		cfg.RootCAs = o.rootCAs
	}
	if o.insecureSkipVerify {
		cfg.InsecureSkipVerify = true
	}
	return cfg
}

func (o *options) buildHTTPClient() *http.Client {
	if o.httpClient != nil {
		// Caller owns the client entirely; do not mutate it.
		return o.httpClient
	}
	var rt http.RoundTripper
	if o.transport != nil {
		rt = o.transport
	} else {
		rt = defaultHTTPTransport(o.buildTLSConfig(), o.timeout)
	}
	// No http.Client.Timeout: it would also cut streaming downloads (whose body
	// is read by the caller) short. The per-attempt deadline for buffered calls
	// is applied through the request context in roundtrip instead.
	return &http.Client{Transport: rt}
}

// WithHTTPClient supplies a fully-configured *http.Client. When set, the
// transport/TLS/timeout options are ignored (the caller owns the client).
func WithHTTPClient(hc *http.Client) Option {
	return func(o *options) error {
		if hc == nil {
			return errors.New("gerrit: WithHTTPClient requires a non-nil client")
		}
		o.httpClient = hc
		return nil
	}
}

// WithTransport overrides the http.RoundTripper used by the default client.
func WithTransport(rt http.RoundTripper) Option {
	return func(o *options) error {
		if rt == nil {
			return errors.New("gerrit: WithTransport requires a non-nil round tripper")
		}
		o.transport = rt
		return nil
	}
}

// WithTLSConfig sets a base *tls.Config. MinVersion is raised to TLS 1.2 if left
// unset.
func WithTLSConfig(cfg *tls.Config) Option {
	return func(o *options) error {
		o.tlsConfig = cfg
		return nil
	}
}

// WithClientCertificate adds a client certificate for mutual TLS.
func WithClientCertificate(cert tls.Certificate) Option {
	return func(o *options) error {
		o.clientCerts = append(o.clientCerts, cert)
		return nil
	}
}

// WithRootCAs pins the set of root CAs used to verify the server certificate.
func WithRootCAs(pool *x509.CertPool) Option {
	return func(o *options) error {
		o.rootCAs = pool
		return nil
	}
}

// WithInsecureSkipVerify disables TLS verification. This is strongly
// discouraged and is logged as a warning at construction time.
func WithInsecureSkipVerify() Option {
	return func(o *options) error {
		o.insecureSkipVerify = true
		return nil
	}
}

// WithAuth sets a custom Authenticator (e.g. SPNEGO/Kerberos).
func WithAuth(a Authenticator) Option {
	return func(o *options) error {
		if a == nil {
			return errors.New("gerrit: WithAuth requires a non-nil authenticator")
		}
		o.auth = a
		return nil
	}
}

// WithBasicAuth authenticates with HTTP Basic credentials (Gerrit's primary
// documented REST auth, over the /a/ namespace).
func WithBasicAuth(username, password string) Option {
	return WithAuth(BasicAuth{Username: username, Password: password})
}

// WithAccessToken authenticates with Gerrit's documented "access_token" query
// parameter.
func WithAccessToken(token string) Option {
	return WithAuth(TokenAuth{Token: token})
}

// WithAnonymous disables authentication (public, read-only access).
func WithAnonymous() Option { return WithAuth(Anonymous()) }

// WithRetry sets the retry policy. Pass RetryPolicy{MaxAttempts: 1} to disable
// retries.
func WithRetry(p RetryPolicy) Option {
	return func(o *options) error {
		o.retry = p
		return nil
	}
}

// WithRateLimit caps client-side request rate to rps requests per second with
// the given burst. A rps <= 0 disables limiting.
func WithRateLimit(rps float64, burst int) Option {
	return func(o *options) error {
		o.rps = rps
		o.burst = burst
		return nil
	}
}

// WithLogger enables debug logging of the request lifecycle (with credentials
// redacted).
func WithLogger(l *slog.Logger) Option {
	return func(o *options) error {
		o.logger = l
		return nil
	}
}

// WithObserver registers a lifecycle Observer for metrics/tracing.
func WithObserver(obs Observer) Option {
	return func(o *options) error {
		if obs == nil {
			return errors.New("gerrit: WithObserver requires a non-nil observer")
		}
		o.observer = obs
		return nil
	}
}

// WithUserAgent overrides the User-Agent header.
func WithUserAgent(ua string) Option {
	return func(o *options) error {
		if ua != "" {
			o.userAgent = ua
		}
		return nil
	}
}

// WithTimeout sets the per-attempt deadline (default 30s) as a safety net
// alongside context deadlines. Each retry attempt of a buffered call gets its
// own budget covering the request, the response headers and the body read; an
// attempt that times out while the caller's context is still live is retried
// like any transient failure. Streaming calls (GetContentReader, GetPatchReader,
// DoStream) apply it only to the wait for response headers, on the default
// transport, so a large download is never cut short by it. A d <= 0 disables
// the deadline. The setting applies to custom http.Clients as well, since it is
// enforced through the request context.
func WithTimeout(d time.Duration) Option {
	return func(o *options) error {
		o.timeout = d
		return nil
	}
}

// WithMaxResponseBytes caps how many bytes are read from a response body,
// bounding memory use against hostile or buggy servers. A value <= 0 restores
// the default.
func WithMaxResponseBytes(n int64) Option {
	return func(o *options) error {
		if n <= 0 {
			n = defaultMaxResponseBytes
		}
		o.maxRespBytes = n
		return nil
	}
}

// WithRequestIDFunc customises generation of the per-request correlation id
// (sent as X-Request-Id and echoed in errors/observers).
func WithRequestIDFunc(fn func() string) Option {
	return func(o *options) error {
		if fn == nil {
			return errors.New("gerrit: WithRequestIDFunc requires a non-nil function")
		}
		o.reqIDFunc = fn
		return nil
	}
}
