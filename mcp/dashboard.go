package mcp

import (
	"context"
	"encoding/json"

	themls "github.com/teslashibe/themls-go"
	"github.com/teslashibe/mcptool"
)

// GetDashboardInput is the typed input for themls_get_dashboard.
type GetDashboardInput struct{}

func getDashboard(ctx context.Context, c *themls.Client, _ GetDashboardInput) (any, error) {
	return c.GetDashboard(ctx)
}

// GetPathInput is the typed input for themls_get_path.
type GetPathInput struct {
	Path string `json:"path" jsonschema:"description=Path under www.themls.com (e.g. /MemberDashboard /MyMLSPortal/Inbox /mymlsportal),required"`
}

func getPath(ctx context.Context, c *themls.Client, in GetPathInput) (any, error) {
	html, err := c.GetPath(ctx, in.Path)
	if err != nil {
		return nil, err
	}
	return map[string]any{"path": in.Path, "html": html}, nil
}

// GetJSONInput is the typed input for themls_get_json.
type GetJSONInput struct {
	Path string `json:"path" jsonschema:"description=Path under www.themls.com expected to return JSON (e.g. /DashboardsAPI/api/Client/...),required"`
}

func getJSON(ctx context.Context, c *themls.Client, in GetJSONInput) (any, error) {
	raw, err := c.GetJSON(ctx, in.Path)
	if err != nil {
		return nil, err
	}
	// Best-effort decode for nicer agent output; fall back to raw text.
	var parsed any
	if json.Unmarshal(raw, &parsed) == nil {
		return map[string]any{"path": in.Path, "data": parsed}, nil
	}
	return map[string]any{"path": in.Path, "raw": string(raw)}, nil
}

var pageTools = []mcptool.Tool{
	mcptool.Define[*themls.Client, GetDashboardInput](
		"themls_get_dashboard",
		"Fetch a normalized snapshot of /MemberDashboard (URL, status, title, byte size).",
		"GetDashboard",
		getDashboard,
	),
	mcptool.Define[*themls.Client, GetPathInput](
		"themls_get_path",
		"Fetch the raw HTML of any authenticated path under www.themls.com (e.g. /MyMLSPortal/Inbox, /mymlsportal).",
		"GetPath",
		getPath,
	),
	mcptool.Define[*themls.Client, GetJSONInput](
		"themls_get_json",
		"Fetch and parse JSON from an authenticated path (e.g. /DashboardsAPI/api/Client/...). Falls back to raw text if not valid JSON.",
		"GetJSON",
		getJSON,
	),
}
