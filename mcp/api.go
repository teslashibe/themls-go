package mcp

import (
	"context"
	"encoding/json"
	"net/http"

	"github.com/teslashibe/mcptool"
	themls "github.com/teslashibe/themls-go"
)

// RequestInput is the input for themls_request, the universal MLS API tool.
type RequestInput struct {
	Method string         `json:"method,omitempty" jsonschema:"description=HTTP method (GET or POST). Defaults to GET."`
	Path   string         `json:"path" jsonschema:"description=API path under www.themls.com (e.g. /ContactsAPI/api/Contacts/GetContacts/C144326),required"`
	Body   map[string]any `json:"body,omitempty" jsonschema:"description=Optional JSON request body for POST endpoints."`
}

func request(ctx context.Context, c *themls.Client, in RequestInput) (any, error) {
	method := in.Method
	if method == "" {
		method = http.MethodGet
	}
	var body any
	if in.Body != nil {
		body = in.Body
	}
	status, raw, err := c.Request(ctx, method, in.Path, body)
	if err != nil {
		return nil, err
	}
	out := map[string]any{"status": status, "path": in.Path}
	var parsed any
	if len(raw) > 0 && json.Unmarshal(raw, &parsed) == nil {
		out["data"] = parsed
	} else {
		out["raw"] = string(raw)
	}
	return out, nil
}

// ListContactsInput is the input for themls_list_contacts.
type ListContactsInput struct {
	AgentID  string `json:"agent_id,omitempty" jsonschema:"description=Agent MLS id (e.g. C144326). Defaults to the logged-in agent."`
	Page     int    `json:"page,omitempty" jsonschema:"description=1-based page number (default 1)."`
	PageSize int    `json:"page_size,omitempty" jsonschema:"description=Results per page (default 25)."`
	Search   string `json:"search,omitempty" jsonschema:"description=Optional name/email search text."`
}

func listContacts(ctx context.Context, c *themls.Client, in ListContactsInput) (any, error) {
	return c.ListContacts(ctx, in.AgentID, in.Page, in.PageSize, in.Search)
}

// GetNotificationsInput is the input for themls_get_notifications.
type GetNotificationsInput struct {
	AgentID string `json:"agent_id,omitempty" jsonschema:"description=Agent MLS id (e.g. C144326). Defaults to the logged-in agent."`
}

func getNotifications(ctx context.Context, c *themls.Client, in GetNotificationsInput) (any, error) {
	return c.GetAgentNotifications(ctx, in.AgentID)
}

var apiTools = []mcptool.Tool{
	mcptool.Define[*themls.Client, RequestInput](
		"themls_request",
		"Call any TheMLS data API path (GET or POST+body). See README for the endpoint catalog.",
		"Request",
		request,
	),
	mcptool.Define[*themls.Client, ListContactsInput](
		"themls_list_contacts",
		"List the agent's contacts/clients (name, email, role, activity, cart/favorite counts). Supports paging + search.",
		"ListContacts",
		listContacts,
	),
	mcptool.Define[*themls.Client, GetNotificationsInput](
		"themls_get_notifications",
		"Get the agent's MemberDashboard notifications.",
		"GetAgentNotifications",
		getNotifications,
	),
}
