// Package themls is a Go client + MCP tool surface for
// www.themls.com (TheMLS / CLAW — Combined LA Westside Multiple
// Listing Service). There is no public API; this is reverse-engineered
// from the website.
//
// # Authentication
//
// The website posts UserName + Password to
// /CLAW.Security.AuthServer/Account/Login and receives:
//
//   - HTTP 200 with a JSON envelope describing the redirect target,
//     session lifetime, and a serialized user_info blob
//   - Two Set-Cookie headers: MLS-AUTH (the session token, ~1.4kB
//     base64) and MLS-EXP (session lifetime metadata)
//
// Both cookies are scoped to .themls.com and are required for
// subsequent dashboard requests. The session is short-lived (~180
// minutes by default per MLS-EXP) — the package surfaces a typed
// Expiration on the User envelope so callers can refresh proactively.
package themls

import (
	"net/http"
	"net/http/cookiejar"
	"sync"
	"time"
)

const (
	baseURL          = "https://www.themls.com"
	loginPath        = "/CLAW.Security.AuthServer/Account/Login"
	loginSessionPath = "/CLAW.Security.AuthServer/Account/LoginSession"
	dashboardPath    = "/MemberDashboard"
	defaultUserAgent = "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/131.0.0.0 Safari/537.36"
	defaultRetries   = 3
	defaultRetryBase = 500 * time.Millisecond
)

// Client talks to www.themls.com.
type Client struct {
	auth       Auth
	httpClient *http.Client
	userAgent  string
	maxRetries int
	retryBase  time.Duration
	minGap     time.Duration

	gapMu     sync.Mutex
	lastReqAt time.Time

	loginOnce sync.Once
	loginErr  error

	authMu sync.RWMutex
}

// Option configures a Client.
type Option func(*Client)

// WithUserAgent overrides the default browser User-Agent string.
func WithUserAgent(ua string) Option { return func(c *Client) { c.userAgent = ua } }

// WithRetry sets retry policy.
func WithRetry(maxRetries int, base time.Duration) Option {
	return func(c *Client) {
		c.maxRetries = maxRetries
		c.retryBase = base
	}
}

// WithHTTPClient overrides the default http.Client. Nil is ignored.
func WithHTTPClient(hc *http.Client) Option {
	return func(c *Client) {
		if hc != nil {
			c.httpClient = hc
		}
	}
}

// WithMinRequestGap sets the minimum gap between consecutive requests.
func WithMinRequestGap(d time.Duration) Option {
	return func(c *Client) { c.minGap = d }
}

// New constructs a Client. Either (Username + Password) or AuthCookie
// must be supplied on Auth.
func New(auth Auth, opts ...Option) (*Client, error) {
	if auth.AuthCookie == "" && (auth.Username == "" || auth.Password == "") {
		return nil, ErrInvalidAuth
	}
	jar, _ := cookiejar.New(nil)
	c := &Client{
		auth:       auth,
		httpClient: &http.Client{Timeout: 30 * time.Second, Jar: jar},
		userAgent:  defaultUserAgent,
		maxRetries: defaultRetries,
		retryBase:  defaultRetryBase,
		minGap:     400 * time.Millisecond,
	}
	for _, o := range opts {
		o(c)
	}
	return c, nil
}

// AuthSnapshot returns the cached auth credentials.
func (c *Client) AuthSnapshot() Auth {
	c.authMu.RLock()
	defer c.authMu.RUnlock()
	return c.auth
}
