package mcp

import (
	"context"

	"github.com/teslashibe/mcptool"
	themls "github.com/teslashibe/themls-go"
)

type agentInput struct {
	AgentID string `json:"agent_id,omitempty" jsonschema:"description=Agent MLS id (e.g. C144326). Defaults to the logged-in agent."`
}

func getSettings(ctx context.Context, c *themls.Client, in agentInput) (any, error) {
	return c.GetSettings(ctx, in.AgentID)
}
func getShowings(ctx context.Context, c *themls.Client, in agentInput) (any, error) {
	return c.GetShowingCounts(ctx, in.AgentID)
}
func getOpenHouses(ctx context.Context, c *themls.Client, in agentInput) (any, error) {
	return c.GetOpenHouseLinks(ctx, in.AgentID)
}
func getMarketWatchAreas(ctx context.Context, c *themls.Client, in agentInput) (any, error) {
	return c.GetMarketWatchAreas(ctx, in.AgentID)
}

type quickLinksInput struct{}

func getQuickLinks(ctx context.Context, c *themls.Client, _ quickLinksInput) (any, error) {
	return c.GetQuickLinkBanners(ctx)
}

type marketWatchInput struct {
	AgentID    string `json:"agent_id,omitempty" jsonschema:"description=Agent MLS id. Defaults to the logged-in agent."`
	Commercial bool   `json:"commercial,omitempty" jsonschema:"description=Return the commercial feed instead of residential."`
}

func getMarketWatch(ctx context.Context, c *themls.Client, in marketWatchInput) (any, error) {
	return c.GetMarketWatch(ctx, in.AgentID, in.Commercial)
}

type globalSearchInput struct {
	Text    string `json:"text" jsonschema:"description=Search text (area, agent, office, MLS#, address),required"`
	AgentID string `json:"agent_id,omitempty" jsonschema:"description=Agent MLS id. Defaults to the logged-in agent."`
}

func globalSearch(ctx context.Context, c *themls.Client, in globalSearchInput) (any, error) {
	return c.GlobalSearch(ctx, in.Text, in.AgentID)
}

type communicationsInput struct {
	Search   string `json:"search,omitempty" jsonschema:"description=Optional search term."`
	Page     int    `json:"page,omitempty" jsonschema:"description=1-based page (default 1)."`
	PageSize int    `json:"page_size,omitempty" jsonschema:"description=Items per page (default 25)."`
}

func getCommunications(ctx context.Context, c *themls.Client, in communicationsInput) (any, error) {
	return c.GetCommunications(ctx, in.Search, in.Page, in.PageSize)
}

type ratingCountsInput struct {
	ContactKey int `json:"contact_key" jsonschema:"description=Contact key (from list_contacts),required"`
}

func getRatingCounts(ctx context.Context, c *themls.Client, in ratingCountsInput) (any, error) {
	return c.GetContactRatingCounts(ctx, in.ContactKey)
}

func logUserActivity(ctx context.Context, c *themls.Client, in agentInput) (any, error) {
	if err := c.LogUserActivity(ctx, in.AgentID); err != nil {
		return nil, err
	}
	return map[string]any{"ok": true}, nil
}

var endpointTools = []mcptool.Tool{
	mcptool.Define[*themls.Client, agentInput](
		"themls_get_settings",
		"Get the agent's saved display/report settings.",
		"GetSettings", getSettings),
	mcptool.Define[*themls.Client, agentInput](
		"themls_get_showings",
		"Get the agent's showing/appointment portlet counts (on-market, active showings).",
		"GetShowingCounts", getShowings),
	mcptool.Define[*themls.Client, agentInput](
		"themls_get_open_houses",
		"Get the agent's open-house links.",
		"GetOpenHouseLinks", getOpenHouses),
	mcptool.Define[*themls.Client, quickLinksInput](
		"themls_get_quicklinks",
		"Get the MemberDashboard quick-link banners.",
		"GetQuickLinkBanners", getQuickLinks),
	mcptool.Define[*themls.Client, agentInput](
		"themls_get_market_watch_areas",
		"Get the area ids the agent watches.",
		"GetMarketWatchAreas", getMarketWatchAreas),
	mcptool.Define[*themls.Client, marketWatchInput](
		"themls_get_market_watch",
		"Get the agent's market-watch feed: listing price/status changes by area.",
		"GetMarketWatch", getMarketWatch),
	mcptool.Define[*themls.Client, globalSearchInput](
		"themls_global_search",
		"TheMLS global search across areas, agents, offices, MLS#, addresses.",
		"GlobalSearch", globalSearch),
	mcptool.Define[*themls.Client, communicationsInput](
		"themls_get_communications",
		"List the agent's sent communications (subject, recipient, MLS#s). Paged + searchable.",
		"GetCommunications", getCommunications),
	mcptool.Define[*themls.Client, ratingCountsInput](
		"themls_get_contact_rating_counts",
		"Get a contact's favorite/maybe/rejected listing counts by contact_key.",
		"GetContactRatingCounts", getRatingCounts),
	mcptool.Define[*themls.Client, agentInput](
		"themls_log_user_activity",
		"Record a benign user-activity log entry (self-scoped write; connectivity/write check).",
		"LogUserActivity", logUserActivity),
}
