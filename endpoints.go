package themls

import (
	"context"
	"fmt"
	"net/http"
	"strconv"
)

// This file wraps the MLS dashboard endpoints whose request shapes were
// captured from the MemberDashboard SPA bundles and verified live. Sprawling
// payloads (market watch, global search, open houses) are returned as decoded
// JSON (any) rather than over-fitted structs; small, stable shapes are typed.

func (c *Client) resolveAgent(agentID string) (string, error) {
	if agentID == "" {
		agentID = c.agentID()
	}
	if agentID == "" {
		return "", fmt.Errorf("%w: agent id required (e.g. C144326)", ErrInvalidParams)
	}
	return agentID, nil
}

// --- Settings ---

// AgentSetting is one row from GetSettingsByAgent.
type AgentSetting struct {
	SettingID   int    `json:"SettingId"`
	Name        string `json:"Name"`
	DisplayName string `json:"DisplayName"`
	Value       string `json:"Value"`
	ModuleID    int    `json:"ModuleId"`
}

// GetSettings returns the agent's saved display/report settings.
func (c *Client) GetSettings(ctx context.Context, agentID string) ([]AgentSetting, error) {
	agentID, err := c.resolveAgent(agentID)
	if err != nil {
		return nil, err
	}
	var out struct {
		AgentSettings []AgentSetting `json:"AgentSettings"`
	}
	if err := c.RequestJSON(ctx, http.MethodGet, "/MLSSettingsAPI/api/settings/GetSettingsByAgent/"+agentID, nil, &out); err != nil {
		return nil, err
	}
	return out.AgentSettings, nil
}

// --- Showings (by appointment) ---

// GetShowingCounts returns the agent's showing/appointment portlet counts as
// decoded JSON (MyByAppointment envelope).
func (c *Client) GetShowingCounts(ctx context.Context, agentID string) (any, error) {
	agentID, err := c.resolveAgent(agentID)
	if err != nil {
		return nil, err
	}
	var out any
	if err := c.RequestJSON(ctx, http.MethodGet, "/MemberDashboardAPI/api/ByAppointment/GetShowingPortletCounts/"+agentID+"/", nil, &out); err != nil {
		return nil, err
	}
	return out, nil
}

// --- Open houses ---

// GetOpenHouseLinks returns the agent's open-house links as decoded JSON.
func (c *Client) GetOpenHouseLinks(ctx context.Context, agentID string) (any, error) {
	agentID, err := c.resolveAgent(agentID)
	if err != nil {
		return nil, err
	}
	var out any
	if err := c.RequestJSON(ctx, http.MethodGet, "/MemberDashboardAPI/api/OpenHouse/GetOpenHouseLinks/"+agentID, nil, &out); err != nil {
		return nil, err
	}
	return out, nil
}

// --- Quick links / banners ---

// GetQuickLinkBanners returns the MemberDashboard quick-link banners.
func (c *Client) GetQuickLinkBanners(ctx context.Context) (any, error) {
	var out any
	if err := c.RequestJSON(ctx, http.MethodGet, "/MemberDashboardAPI/api/QuickLinks/Banners", nil, &out); err != nil {
		return nil, err
	}
	return out, nil
}

// --- Market watch ---

// GetMarketWatchAreas returns the area ids the agent watches.
func (c *Client) GetMarketWatchAreas(ctx context.Context, agentID string) (any, error) {
	agentID, err := c.resolveAgent(agentID)
	if err != nil {
		return nil, err
	}
	var out any
	if err := c.RequestJSON(ctx, http.MethodGet, "/CLAWAPI/api/MarketWatch/GetAllAreas/"+agentID+"/", nil, &out); err != nil {
		return nil, err
	}
	return out, nil
}

// GetMarketWatch returns the agent's market-watch feed (listing changes:
// price changes, status changes, etc.). comm selects the commercial feed.
func (c *Client) GetMarketWatch(ctx context.Context, agentID string, comm bool) (any, error) {
	agentID, err := c.resolveAgent(agentID)
	if err != nil {
		return nil, err
	}
	var out any
	path := "/CLAWAPI/api/MarketWatch/GetMarketWatch/" + agentID + "/" + strconv.FormatBool(comm) + "/"
	if err := c.RequestJSON(ctx, http.MethodGet, path, nil, &out); err != nil {
		return nil, err
	}
	return out, nil
}

// --- Global search (autocomplete-style multi-category) ---

// GlobalSearch runs TheMLS global search (areas, agents, offices, MLS#, etc.)
// and returns the categorized results as decoded JSON.
func (c *Client) GlobalSearch(ctx context.Context, text, agentID string) (any, error) {
	if text == "" {
		return nil, fmt.Errorf("%w: search text required", ErrInvalidParams)
	}
	// agentID is optional here; fall back to the configured agent if present.
	if agentID == "" {
		agentID = c.agentID()
	}
	body := map[string]any{
		"SearchText":         text,
		"CountByCategory":    5,
		"AgentId":            agentID,
		"Category":           0,
		"ValueIdForMultiple": "",
		"IdsToExclude":       "",
	}
	var out any
	if err := c.RequestJSON(ctx, http.MethodPost, "/CLAWAPI/api/GlobalSearch/MultiSearch", body, &out); err != nil {
		return nil, err
	}
	return out, nil
}

// --- Communications (comm tracker) ---

// Communication is one sent communication (email/share) from the agent.
type Communication struct {
	ID       int64  `json:"Id"`
	Subject  string `json:"Subject"`
	To       string `json:"To"`
	MlsNums  string `json:"MlsNums"`
	MlsCount int    `json:"MlsCount"`
}

// CommunicationsResult is one page of the comm-tracker feed.
type CommunicationsResult struct {
	Communications []Communication `json:"Communications"`
}

// GetCommunications returns a page of the agent's sent communications.
func (c *Client) GetCommunications(ctx context.Context, search string, page, pageSize int) (*CommunicationsResult, error) {
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = 25
	}
	body := map[string]any{
		"shareTypes":   "-1",
		"searchTerm":   search,
		"pageNumber":   page,
		"itemsPerPage": pageSize,
		"sortBy":       "SendDateDisplay",
		"sortDesc":     true,
	}
	var out struct {
		Element CommunicationsResult `json:"element"`
	}
	if err := c.RequestJSON(ctx, http.MethodPost, "/CommTrackerAPI/api/Communication/GetCommunicationByAgent", body, &out); err != nil {
		return nil, err
	}
	return &out.Element, nil
}

// --- Contact dashboard rating counts ---

// ContactRatingCounts holds a contact's favorite/maybe/rejected listing counts.
type ContactRatingCounts struct {
	ContactKey int `json:"contactKey"`
	Favorite   int `json:"favorite"`
	Maybe      int `json:"maybe"`
	Rejected   int `json:"rejected"`
}

// GetContactRatingCounts returns how many listings a contact has marked
// favorite / maybe / rejected on their client dashboard.
func (c *Client) GetContactRatingCounts(ctx context.Context, contactKey int) (*ContactRatingCounts, error) {
	if contactKey <= 0 {
		return nil, fmt.Errorf("%w: contactKey required", ErrInvalidParams)
	}
	get := func(action string) (int, error) {
		var out struct {
			Message string `json:"Message"`
		}
		if err := c.RequestJSON(ctx, http.MethodGet, fmt.Sprintf("/DashboardsAPI/api/Dashboards/%s/%d", action, contactKey), nil, &out); err != nil {
			return 0, err
		}
		n, _ := strconv.Atoi(out.Message)
		return n, nil
	}
	res := &ContactRatingCounts{ContactKey: contactKey}
	var err error
	if res.Favorite, err = get("GetFavoriteCount"); err != nil {
		return nil, err
	}
	if res.Maybe, err = get("GetMaybeCount"); err != nil {
		return nil, err
	}
	if res.Rejected, err = get("GetRejectedCount"); err != nil {
		return nil, err
	}
	return res, nil
}

// --- Write: user activity log ---

// LogUserActivity records a user activity log entry (a benign, self-scoped
// write the search UI fires). Useful as a connectivity/write check.
func (c *Client) LogUserActivity(ctx context.Context, agentID string) error {
	agentID, err := c.resolveAgent(agentID)
	if err != nil {
		return err
	}
	return c.RequestJSON(ctx, http.MethodPost, "/MLSListingSearchAPI/api/AgentOptions/SetUserLog/", map[string]any{"UserName": agentID}, nil)
}
