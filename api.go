package themls

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

// The MLS data API lives on www.themls.com under a family of ASP.NET Web
// API prefixes (NOT a single /DashboardsAPI path — that 404s). Each area is
// reached as:
//
//	/{Area}API/api/{Controller}/{Action}[/{param}]
//
// Most list/search actions are POST with a JSON body; some getters are GET
// with the agent id in the path. Auth is the MLS-AUTH cookie (the MLS-EXP
// cookie is sent alongside for parity but MLS-AUTH alone is accepted).
//
// Known areas (non-exhaustive — see README for the catalog):
//
//	ContactsAPI, DashboardsAPI, MemberDashboardAPI, MLSListingAPI,
//	MLSListingSearchAPI, MLSSettingsAPI, ReportsAPI, CommTrackerAPI,
//	CLAWAPI (GlobalSearch), ReverseProspectingAPI.

// Request is the universal primitive for the MLS data API: it issues an
// authenticated request to an arbitrary path and returns the HTTP status and
// raw response body. body may be nil, []byte/string/json.RawMessage (sent
// verbatim), or any value (JSON-marshaled).
//
// Unlike the page helpers, Request returns the response body for every status
// except 401, so callers can surface the server's own error message instead
// of a bare "not found". A 401 returns ErrUnauthorized so the session can be
// refreshed.
func (c *Client) Request(ctx context.Context, method, path string, body any) (int, []byte, error) {
	payload, err := marshalBody(body)
	if err != nil {
		return 0, nil, err
	}
	if err := c.ensureLoggedIn(ctx); err != nil {
		return 0, nil, err
	}
	if method == "" {
		method = http.MethodGet
	}
	method = strings.ToUpper(method)
	full := baseURL + normalizePath(path)

	// Mirror doRetried's resilience: retry on rate-limit (429) and 5xx with
	// backoff, while still returning the server's real status+body for 4xx so
	// callers see a meaningful message instead of a bare sentinel.
	var lastStatus int
	var lastRaw []byte
	for attempt := 0; attempt <= c.maxRetries; attempt++ {
		if attempt > 0 {
			select {
			case <-ctx.Done():
				return 0, nil, ctx.Err()
			case <-time.After(c.backoff(attempt)):
			}
		}
		status, raw, err := c.apiOnce(ctx, method, full, payload)
		if err != nil {
			if errors.Is(err, ErrRateLimited) {
				lastStatus, lastRaw = status, raw
				continue
			}
			return 0, nil, err
		}
		if status >= 500 {
			lastStatus, lastRaw = status, raw
			continue
		}
		if status == http.StatusUnauthorized {
			return status, raw, ErrUnauthorized
		}
		return status, raw, nil
	}
	// Retries exhausted on 429/5xx: surface the last status+body (RequestJSON
	// turns the non-2xx into a descriptive error).
	return lastStatus, lastRaw, nil
}

// apiOnce performs a single authenticated API request. It returns
// ErrRateLimited (and extends the request gap) on a 429; transport failures
// are wrapped in ErrRequestFailed.
func (c *Client) apiOnce(ctx context.Context, method, full string, payload []byte) (int, []byte, error) {
	c.waitForGap(ctx)
	if ctx.Err() != nil {
		return 0, nil, ctx.Err()
	}
	var rdr io.Reader
	if payload != nil {
		rdr = bytes.NewReader(payload)
	}
	req, err := http.NewRequestWithContext(ctx, method, full, rdr)
	if err != nil {
		return 0, nil, fmt.Errorf("%w: %v", ErrRequestFailed, err)
	}
	c.setCommonHeaders(req, "application/json;charset=utf-8")
	req.Header.Set("Accept", "application/json, text/plain, */*")
	req.Header.Set("Referer", baseURL+"/MemberDashboard/")
	// Tell CLAW to answer auth failures with a 401 JSON body instead of a
	// 302 to the login page (which would otherwise mask the real status).
	req.Header.Set("inhibit_redirect_unauthorized", "true")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return 0, nil, fmt.Errorf("%w: %v", ErrRequestFailed, err)
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(resp.Body)
	c.captureCookies(resp)

	if resp.StatusCode == http.StatusTooManyRequests {
		c.gapMu.Lock()
		if earliest := time.Now().Add(60 * time.Second); c.lastReqAt.Before(earliest) {
			c.lastReqAt = earliest
		}
		c.gapMu.Unlock()
		return resp.StatusCode, raw, fmt.Errorf("%w: 429", ErrRateLimited)
	}
	return resp.StatusCode, raw, nil
}

// RequestJSON calls Request and decodes a successful (2xx) JSON body into out.
// Non-2xx responses return an error that includes the status and the server's
// response body, so the caller gets a meaningful message.
func (c *Client) RequestJSON(ctx context.Context, method, path string, body, out any) error {
	status, raw, err := c.Request(ctx, method, path, body)
	if err != nil {
		return err
	}
	if status < 200 || status >= 300 {
		return fmt.Errorf("%w: HTTP %d on %s: %s", ErrRequestFailed, status, path, truncate(strings.TrimSpace(string(raw)), 300))
	}
	if out == nil {
		return nil
	}
	if err := json.Unmarshal(raw, out); err != nil {
		return fmt.Errorf("%w: malformed JSON from %s: %v", ErrRequestFailed, path, err)
	}
	return nil
}

func marshalBody(body any) ([]byte, error) {
	switch b := body.(type) {
	case nil:
		return nil, nil
	case []byte:
		return b, nil
	case json.RawMessage:
		return b, nil
	case string:
		if b == "" {
			return nil, nil
		}
		return []byte(b), nil
	default:
		m, err := json.Marshal(body)
		if err != nil {
			return nil, fmt.Errorf("%w: %v", ErrInvalidParams, err)
		}
		return m, nil
	}
}

func (c *Client) agentID() string {
	c.authMu.RLock()
	defer c.authMu.RUnlock()
	return c.auth.Username
}

// --- Typed helpers (verified-live flows) ---

// Contact is one entry from the agent's contact dashboard.
type Contact struct {
	ContactKey      int    `json:"ContactKey"`
	Name            string `json:"Name"`
	Email           string `json:"Email"`
	Phone           string `json:"Phone"`
	Role            string `json:"Role"`
	Status          string `json:"Status"`
	Messages        int    `json:"Messages"`
	Favorites       int    `json:"Favorites"`
	CartCount       int    `json:"CartCount"`
	HasActiveSearch bool   `json:"HasActiveSearch"`
	CreatedOn       string `json:"CreatedOn"`
	DashboardURL    string `json:"DashboardURL"`
}

// ContactsResult is one page of the contact dashboard.
type ContactsResult struct {
	Contacts   []Contact `json:"Contacts"`
	TotalCount int       `json:"TotalCount,omitempty"`
}

// ListContacts returns a page of the agent's contacts. agentID defaults to
// the client's configured Username (the agent's MLS id, e.g. "C144326"); it
// must be supplied if the client was created from a pasted cookie.
func (c *Client) ListContacts(ctx context.Context, agentID string, page, pageSize int, search string) (*ContactsResult, error) {
	if agentID == "" {
		agentID = c.agentID()
	}
	if agentID == "" {
		return nil, fmt.Errorf("%w: agent id required (e.g. C144326)", ErrInvalidParams)
	}
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = 25
	}
	body := map[string]any{
		"pageSize":   pageSize,
		"page":       page,
		"searchText": search,
		"sortBy":     "LASTACTIVITY DESC,NAME ASC,CREATEDON DESC",
		"filters": []map[string]any{
			{"name": "dashboardstatus", "values": []any{}},
			{"name": "contactrole", "values": []any{}},
		},
	}
	var out ContactsResult
	if err := c.RequestJSON(ctx, http.MethodPost, "/ContactsAPI/api/Contacts/GetContacts/"+agentID, body, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// AgentNotifications is the envelope returned by GetAgentNotifications.
type AgentNotifications struct {
	Code     int   `json:"Code"`
	Elements []any `json:"element"`
}

// GetAgentNotifications returns the agent's dashboard notifications.
func (c *Client) GetAgentNotifications(ctx context.Context, agentID string) (*AgentNotifications, error) {
	if agentID == "" {
		agentID = c.agentID()
	}
	if agentID == "" {
		return nil, fmt.Errorf("%w: agent id required (e.g. C144326)", ErrInvalidParams)
	}
	var out AgentNotifications
	if err := c.RequestJSON(ctx, http.MethodGet, "/MemberDashboardAPI/api/Agent/GetAgentNotifications/"+agentID, nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}
