package themls

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// Login posts UserName + Password to the CLAW AuthServer:
//
//	POST /CLAW.Security.AuthServer/Account/Login
//	Content-Type: application/x-www-form-urlencoded
//	UserName=<agent id>&Password=<password>
//
// On success the server returns 200 with a JSON envelope (LoginResponse)
// and Set-Cookies MLS-AUTH (session token) + MLS-EXP (session metadata).
// Both cookies are required for subsequent requests.
//
// Login does NOT call ensureLoggedIn — it is the bootstrap.
func (c *Client) Login(ctx context.Context) (*User, error) {
	c.authMu.RLock()
	user := c.auth.Username
	pass := c.auth.Password
	c.authMu.RUnlock()
	if user == "" || pass == "" {
		return nil, fmt.Errorf("%w: username/password required", ErrInvalidAuth)
	}

	form := url.Values{}
	form.Set("UserName", user)
	form.Set("Password", pass)

	raw, _, err := c.doRetried(ctx, http.MethodPost, baseURL+loginPath,
		[]byte(form.Encode()), "application/x-www-form-urlencoded")
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrLoginFailed, err)
	}

	var lr LoginResponse
	if err := json.Unmarshal(raw, &lr); err != nil {
		return nil, fmt.Errorf("%w: malformed login response: %v", ErrLoginFailed, err)
	}
	if lr.UserInfo == "" {
		return nil, fmt.Errorf("%w: no user_info in response", ErrLoginFailed)
	}

	c.authMu.RLock()
	cookie := c.auth.AuthCookie
	c.authMu.RUnlock()
	if cookie == "" {
		return nil, fmt.Errorf("%w: server did not set MLS-AUTH cookie", ErrLoginFailed)
	}

	var u User
	if err := json.Unmarshal([]byte(lr.UserInfo), &u); err != nil {
		return nil, fmt.Errorf("%w: malformed user_info: %v", ErrLoginFailed, err)
	}
	if lr.Expires != "" {
		// Format example: "Sat, 16 May 2026 20:57:37 GMT"
		if t, perr := time.Parse(time.RFC1123, strings.TrimSpace(lr.Expires)); perr == nil {
			u.Expiration = t
		}
	}
	return &u, nil
}

// GetMe re-runs Login if no session exists, then returns the cached
// User envelope. Use Login() directly when you want to force a fresh
// session.
func (c *Client) GetMe(ctx context.Context) (*User, error) {
	c.authMu.RLock()
	hasAuth := c.auth.AuthCookie != ""
	c.authMu.RUnlock()
	if !hasAuth {
		return c.Login(ctx)
	}
	// The site has no JSON /me — re-issuing Login is the most reliable
	// way to recover a typed user envelope. It's a single POST with no
	// 2FA on this account, so it's safe to call.
	return c.Login(ctx)
}
