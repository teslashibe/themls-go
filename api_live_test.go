package themls

import (
	"context"
	"os"
	"testing"
	"time"
)

// Gated live smoke test: set THEMLS_AUTH_COOKIE (+ optional THEMLS_EXP_COOKIE,
// THEMLS_AGENT_ID) to exercise the real API. Skipped otherwise.
func TestLive_ReadFlows(t *testing.T) {
	cookie := os.Getenv("THEMLS_AUTH_COOKIE")
	if cookie == "" {
		t.Skip("THEMLS_AUTH_COOKIE not set; skipping live test")
	}
	agentID := os.Getenv("THEMLS_AGENT_ID")
	c, err := New(Auth{AuthCookie: cookie, ExpCookie: os.Getenv("THEMLS_EXP_COOKIE")})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	res, err := c.ListContacts(ctx, agentID, 1, 3, "")
	if err != nil {
		t.Fatalf("ListContacts: %v", err)
	}
	t.Logf("ListContacts: %d contacts (first email=%q)", len(res.Contacts), firstEmail(res))

	notes, err := c.GetAgentNotifications(ctx, agentID)
	if err != nil {
		t.Fatalf("GetAgentNotifications: %v", err)
	}
	t.Logf("GetAgentNotifications: code=%d elements=%d", notes.Code, len(notes.Elements))

	status, raw, err := c.Request(ctx, "GET", "/MemberDashboardAPI/api/Agent/GetAgentNotifications/"+agentID, nil)
	if err != nil {
		t.Fatalf("Request: %v", err)
	}
	t.Logf("Request generic: status=%d bytes=%d", status, len(raw))

	settings, err := c.GetSettings(ctx, agentID)
	if err != nil {
		t.Fatalf("GetSettings: %v", err)
	}
	t.Logf("GetSettings: %d settings", len(settings))

	if _, err := c.GetShowingCounts(ctx, agentID); err != nil {
		t.Fatalf("GetShowingCounts: %v", err)
	}
	if _, err := c.GetOpenHouseLinks(ctx, agentID); err != nil {
		t.Fatalf("GetOpenHouseLinks: %v", err)
	}
	if _, err := c.GetQuickLinkBanners(ctx); err != nil {
		t.Fatalf("GetQuickLinkBanners: %v", err)
	}
	if _, err := c.GetMarketWatchAreas(ctx, agentID); err != nil {
		t.Fatalf("GetMarketWatchAreas: %v", err)
	}
	if _, err := c.GetMarketWatch(ctx, agentID, false); err != nil {
		t.Fatalf("GetMarketWatch: %v", err)
	}
	if _, err := c.GlobalSearch(ctx, "Venice", agentID); err != nil {
		t.Fatalf("GlobalSearch: %v", err)
	}
	comms, err := c.GetCommunications(ctx, "", 1, 3)
	if err != nil {
		t.Fatalf("GetCommunications: %v", err)
	}
	t.Logf("GetCommunications: %d comms", len(comms.Communications))

	if len(res.Contacts) > 0 {
		if rc, err := c.GetContactRatingCounts(ctx, res.Contacts[0].ContactKey); err != nil {
			t.Fatalf("GetContactRatingCounts: %v", err)
		} else {
			t.Logf("RatingCounts(%d): fav=%d maybe=%d rej=%d", rc.ContactKey, rc.Favorite, rc.Maybe, rc.Rejected)
		}
	}

	// Safe self-scoped write.
	if err := c.LogUserActivity(ctx, agentID); err != nil {
		t.Fatalf("LogUserActivity: %v", err)
	}
	t.Logf("LogUserActivity: ok (write verified)")
}

func firstEmail(r *ContactsResult) string {
	if len(r.Contacts) == 0 {
		return ""
	}
	return r.Contacts[0].Email
}
