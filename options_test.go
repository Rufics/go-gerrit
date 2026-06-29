package gerrit

import (
	"crypto/tls"
	"crypto/x509"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"testing"
	"time"
)

func TestOptions_NilArgsReturnError(t *testing.T) {
	bad := []Option{
		WithHTTPClient(nil),
		WithTransport(nil),
		WithAuth(nil),
		WithObserver(nil),
		WithRequestIDFunc(nil),
	}
	for i, opt := range bad {
		if _, err := New("http://h", opt); err == nil {
			t.Errorf("option %d: expected error", i)
		}
	}
}

func TestOptions_AllSettersConstruct(t *testing.T) {
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	c, err := New("http://h",
		nil, // nil options are skipped
		WithBasicAuth("u", "p"),
		WithAccessToken("t"),
		WithAnonymous(),
		WithRetry(DefaultRetryPolicy()),
		WithRateLimit(5, 10),
		WithLogger(logger),
		WithObserver(ObserverFuncs{}),
		WithUserAgent("custom/1.0"),
		WithUserAgent(""), // empty is ignored
		WithTimeout(15*time.Second),
		WithMaxResponseBytes(0),   // <=0 restores default
		WithMaxResponseBytes(123), // explicit
		WithRequestIDFunc(func() string { return "fixed" }),
	)
	if err != nil {
		t.Fatal(err)
	}
	if c.requestID() != "fixed" {
		t.Errorf("request id func not applied")
	}
}

func TestBuildTLSConfig(t *testing.T) {
	// Default: only a safe minimum version.
	if cfg := defaultOptions().buildTLSConfig(); cfg.MinVersion != tls.VersionTLS12 {
		t.Errorf("default MinVersion = %x", cfg.MinVersion)
	}

	// Fully customised.
	o := defaultOptions()
	o.tlsConfig = &tls.Config{}
	o.clientCerts = []tls.Certificate{{}}
	o.rootCAs = x509.NewCertPool()
	o.insecureSkipVerify = true
	cfg := o.buildTLSConfig()
	if !cfg.InsecureSkipVerify || cfg.MinVersion != tls.VersionTLS12 || len(cfg.Certificates) != 1 || cfg.RootCAs == nil {
		t.Errorf("customised tls config wrong: %+v", cfg)
	}

	// Preset MinVersion is preserved.
	o2 := defaultOptions()
	o2.tlsConfig = &tls.Config{MinVersion: tls.VersionTLS13}
	if cfg2 := o2.buildTLSConfig(); cfg2.MinVersion != tls.VersionTLS13 {
		t.Errorf("preset MinVersion overwritten: %x", cfg2.MinVersion)
	}
}

func TestBuildHTTPClient(t *testing.T) {
	own := &http.Client{}
	o := defaultOptions()
	o.httpClient = own
	if o.buildHTTPClient() != own {
		t.Error("custom http client not returned")
	}

	o2 := defaultOptions()
	o2.transport = http.DefaultTransport
	if o2.buildHTTPClient().Transport != http.DefaultTransport {
		t.Error("custom transport not used")
	}

	if o3 := defaultOptions().buildHTTPClient(); o3.Transport == nil {
		t.Error("default transport not set")
	}
}

func TestTLSAndCertOptionsConstruct(t *testing.T) {
	if _, err := New("https://h",
		WithTLSConfig(&tls.Config{MinVersion: tls.VersionTLS13}),
		WithClientCertificate(tls.Certificate{}),
		WithRootCAs(x509.NewCertPool()),
	); err != nil {
		t.Fatal(err)
	}
}

func TestNew_InsecureSkipVerifyWarns(t *testing.T) {
	// logger == nil path (uses slog.Default()).
	if _, err := New("https://h", WithInsecureSkipVerify()); err != nil {
		t.Fatal(err)
	}
	// logger != nil path.
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	if _, err := New("https://h", WithInsecureSkipVerify(), WithLogger(logger)); err != nil {
		t.Fatal(err)
	}
}

func TestAuthenticators(t *testing.T) {
	newReq := func() *http.Request {
		r, _ := http.NewRequest(http.MethodGet, "http://h/x", nil)
		return r
	}

	if Anonymous().NeedsAuthPrefix() {
		t.Error("anonymous should not need prefix")
	}
	if err := Anonymous().Apply(newReq()); err != nil {
		t.Error(err)
	}

	if err := (BasicAuth{}).Apply(newReq()); err == nil {
		t.Error("empty basic username should error")
	}
	ba := BasicAuth{Username: "u", Password: "p"}
	if !ba.NeedsAuthPrefix() {
		t.Error("basic should need prefix")
	}
	req := newReq()
	if err := ba.Apply(req); err != nil || req.Header.Get("Authorization") == "" {
		t.Errorf("basic apply failed: %v", err)
	}

	if err := (TokenAuth{}).Apply(newReq()); err == nil {
		t.Error("empty access token should error")
	}
	ta := TokenAuth{Token: "z"}
	if !ta.NeedsAuthPrefix() {
		t.Error("token should need prefix")
	}
	req = newReq()
	if err := ta.Apply(req); err != nil || req.URL.Query().Get("access_token") != "z" {
		t.Errorf("token apply failed: %v / %q", err, req.URL.RawQuery)
	}
}

func TestDefaultRequestID(t *testing.T) {
	if id := defaultRequestID(); len(id) != 32 {
		t.Errorf("hex id length = %d, want 32", len(id))
	}

	orig := randRead
	randRead = func([]byte) (int, error) { return 0, errors.New("no entropy") }
	defer func() { randRead = orig }()
	if id := defaultRequestID(); id == "" {
		t.Error("expected non-empty fallback id")
	}
}
