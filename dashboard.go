package themls

import (
	"context"
	"regexp"
	"strings"
)

var titleRe = regexp.MustCompile(`(?is)<title>\s*(.*?)\s*</title>`)

// GetDashboard fetches /MemberDashboard and returns a normalized
// envelope.
func (c *Client) GetDashboard(ctx context.Context) (*DashboardPage, error) {
	body, status, err := c.getBytes(ctx, dashboardPath, nil)
	if err != nil {
		return nil, err
	}
	p := &DashboardPage{
		URL:          baseURL + dashboardPath,
		StatusCode:   status,
		ContentBytes: len(body),
	}
	if m := titleRe.FindStringSubmatch(string(body)); len(m) > 1 {
		p.Title = strings.TrimSpace(m[1])
	}
	return p, nil
}

// GetPath fetches the raw HTML of an arbitrary authenticated path
// under www.themls.com.
//
// Useful paths (READ-ONLY):
//
//   - /MemberDashboard               — agent dashboard (VESTAPLUS shell)
//   - /MyMLSPortal/Inbox             — MLS inbox
//   - /mymlsportal                   — full MyMLSPortal
//   - /DashboardsAPI/api/Client/...  — JSON endpoints fired by the dashboard
//
// The dashboard discovered DashboardsAPI JSON endpoints at:
//   - /DashboardsAPI/api/             (root)
//   - /DashboardsAPI/api/Client/      (per-agent data)
//
// Use GetJSON to call those directly.
func (c *Client) GetPath(ctx context.Context, path string) (string, error) {
	body, _, err := c.getBytes(ctx, path, nil)
	if err != nil {
		return "", err
	}
	return string(body), nil
}

// GetJSON issues a GET against an arbitrary path and returns the raw
// JSON body. Designed for /DashboardsAPI/api/* endpoints whose precise
// surface we have not yet fully modeled.
func (c *Client) GetJSON(ctx context.Context, path string) ([]byte, error) {
	body, _, err := c.getBytes(ctx, path, nil)
	if err != nil {
		return nil, err
	}
	return body, nil
}
