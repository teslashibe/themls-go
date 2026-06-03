package themls

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"math"
	"net/http"
	"net/url"
	"strings"
	"time"
)

func (c *Client) getBytes(ctx context.Context, path string, query url.Values) ([]byte, int, error) {
	full := baseURL + normalizePath(path)
	if len(query) > 0 {
		full += "?" + query.Encode()
	}
	return c.makeRequest(ctx, http.MethodGet, full, nil, "")
}

// normalizePath accepts either a bare path ("/MemberDashboard") or, when the
// caller (often the agent) mistakenly passes a full URL
// ("https://www.themls.com/MemberDashboard"), reduces it to a clean
// leading-slash path. Without this, baseURL+path doubled the scheme/host and
// produced URLs like "https://https://www.themls.com", whose DNS lookup of
// host "https" fails.
func normalizePath(p string) string {
	p = strings.TrimSpace(p)
	if p == "" {
		return "/"
	}
	if strings.HasPrefix(p, "http://") || strings.HasPrefix(p, "https://") || strings.HasPrefix(p, "//") {
		if u, err := url.Parse(p); err == nil {
			p = u.EscapedPath()
			if u.RawQuery != "" {
				p += "?" + u.RawQuery
			}
		}
	}
	if !strings.HasPrefix(p, "/") {
		p = "/" + p
	}
	return p
}

func (c *Client) makeRequest(ctx context.Context, method, rawURL string, body []byte, contentType string) ([]byte, int, error) {
	if err := c.ensureLoggedIn(ctx); err != nil {
		return nil, 0, err
	}
	return c.doRetried(ctx, method, rawURL, body, contentType)
}

func (c *Client) doRetried(ctx context.Context, method, rawURL string, body []byte, contentType string) ([]byte, int, error) {
	var lastErr error
	for attempt := 0; attempt <= c.maxRetries; attempt++ {
		if attempt > 0 {
			wait := c.backoff(attempt)
			select {
			case <-ctx.Done():
				return nil, 0, ctx.Err()
			case <-time.After(wait):
			}
		}
		raw, status, err := c.doRequest(ctx, method, rawURL, body, contentType)
		if err == nil {
			return raw, status, nil
		}
		lastErr = err
		if errors.Is(err, ErrRateLimited) {
			continue
		}
		var httpErr *HTTPError
		if errors.As(err, &httpErr) && httpErr.StatusCode >= 500 {
			continue
		}
		return nil, status, err
	}
	return nil, 0, lastErr
}

func (c *Client) ensureLoggedIn(ctx context.Context) error {
	c.authMu.RLock()
	has := c.auth.AuthCookie != ""
	c.authMu.RUnlock()
	if has {
		return nil
	}
	c.loginOnce.Do(func() {
		_, c.loginErr = c.Login(ctx)
	})
	return c.loginErr
}

func (c *Client) doRequest(ctx context.Context, method, rawURL string, body []byte, contentType string) ([]byte, int, error) {
	c.waitForGap(ctx)
	if ctx.Err() != nil {
		return nil, 0, ctx.Err()
	}

	var bodyReader io.Reader
	if body != nil {
		bodyReader = bytes.NewReader(body)
	}
	req, err := http.NewRequestWithContext(ctx, method, rawURL, bodyReader)
	if err != nil {
		return nil, 0, fmt.Errorf("%w: %v", ErrRequestFailed, err)
	}
	c.setCommonHeaders(req, contentType)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, 0, fmt.Errorf("%w: %v", ErrRequestFailed, err)
	}
	defer resp.Body.Close()

	raw, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, resp.StatusCode, fmt.Errorf("%w: reading body: %v", ErrRequestFailed, err)
	}
	c.captureCookies(resp)

	switch resp.StatusCode {
	case http.StatusOK, http.StatusCreated, http.StatusNoContent,
		http.StatusMovedPermanently, http.StatusFound, http.StatusSeeOther,
		http.StatusTemporaryRedirect, http.StatusPermanentRedirect:
		return raw, resp.StatusCode, nil
	case http.StatusUnauthorized:
		return nil, resp.StatusCode, ErrUnauthorized
	case http.StatusForbidden:
		return nil, resp.StatusCode, ErrForbidden
	case http.StatusNotFound:
		return nil, resp.StatusCode, ErrNotFound
	case http.StatusTooManyRequests:
		c.gapMu.Lock()
		if earliest := time.Now().Add(60 * time.Second); c.lastReqAt.Before(earliest) {
			c.lastReqAt = earliest
		}
		c.gapMu.Unlock()
		return nil, resp.StatusCode, fmt.Errorf("%w: 429", ErrRateLimited)
	default:
		return nil, resp.StatusCode, &HTTPError{StatusCode: resp.StatusCode, Body: truncate(string(raw), 256)}
	}
}

func (c *Client) setCommonHeaders(req *http.Request, contentType string) {
	req.Header.Set("User-Agent", c.userAgent)
	req.Header.Set("Accept", "application/json, text/html, */*;q=0.8")
	req.Header.Set("Accept-Language", "en-US,en;q=0.9")
	req.Header.Set("Referer", baseURL+"/Signin/Login")
	req.Header.Set("Origin", baseURL)
	if contentType != "" {
		req.Header.Set("Content-Type", contentType)
	}
	if cookie := c.cookieString(); cookie != "" {
		req.Header.Set("Cookie", cookie)
	}
}

func (c *Client) cookieString() string {
	var parts []string
	c.authMu.RLock()
	if c.auth.AuthCookie != "" {
		parts = append(parts, "MLS-AUTH="+c.auth.AuthCookie)
	}
	if c.auth.ExpCookie != "" {
		parts = append(parts, "MLS-EXP="+c.auth.ExpCookie)
	}
	c.authMu.RUnlock()
	if c.httpClient != nil && c.httpClient.Jar != nil {
		u, _ := url.Parse(baseURL)
		for _, ck := range c.httpClient.Jar.Cookies(u) {
			if ck.Name == "MLS-AUTH" || ck.Name == "MLS-EXP" {
				continue
			}
			if ck.Value == "" {
				continue
			}
			parts = append(parts, ck.Name+"="+ck.Value)
		}
	}
	return strings.Join(parts, "; ")
}

func (c *Client) captureCookies(resp *http.Response) {
	c.authMu.Lock()
	defer c.authMu.Unlock()
	for _, ck := range resp.Cookies() {
		switch ck.Name {
		case "MLS-AUTH":
			if ck.Value != "" {
				c.auth.AuthCookie = ck.Value
			}
		case "MLS-EXP":
			if ck.Value != "" {
				c.auth.ExpCookie = ck.Value
			}
		}
	}
}

func (c *Client) backoff(attempt int) time.Duration {
	return time.Duration(math.Pow(2, float64(attempt-1))) * c.retryBase
}

func (c *Client) waitForGap(ctx context.Context) {
	c.gapMu.Lock()
	now := time.Now()
	next := c.lastReqAt.Add(c.minGap)
	if now.After(next) {
		next = now
	}
	c.lastReqAt = next
	c.gapMu.Unlock()
	if wait := time.Until(next); wait > 0 {
		select {
		case <-ctx.Done():
		case <-time.After(wait):
		}
	}
}

func truncate(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n] + "..."
}
