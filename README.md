# themls-go

Private Go client + MCP server for [www.themls.com](https://www.themls.com)
(TheMLS / CLAW — Combined LA Westside MLS). There is no public REST
API for end-users; this is reverse-engineered from the website.

## Authentication

The site uses CLAW's IdentityServer-style auth:

```
POST /CLAW.Security.AuthServer/Account/Login
Content-Type: application/x-www-form-urlencoded
UserName=<agent id, e.g. C144326>&Password=<password>
```

Response is `200 application/json` with:

- A `user_info` blob (AgentKey, Email, OfficeName, DRE, MLS code, etc.)
- `Set-Cookie: MLS-AUTH=<~1.4kB session token>`
- `Set-Cookie: MLS-EXP=<session lifetime metadata>`

Both cookies are required for subsequent dashboard requests. Session
lifetime is ~180 minutes; the `User.Expiration` field carries the
parsed `.expires` value so callers can refresh proactively.

## Quick start (library)

```go
package main

import (
    "context"
    "fmt"
    "log"
    "os"

    themls "github.com/teslashibe/themls-go"
)

func main() {
    c, err := themls.New(themls.Auth{
        Username: os.Getenv("THEMLS_USERNAME"), // e.g. "C144326"
        Password: os.Getenv("THEMLS_PASSWORD"),
    })
    if err != nil { log.Fatal(err) }

    me, err := c.Login(context.Background())
    if err != nil { log.Fatal(err) }
    fmt.Printf("logged in as %s — %s (%s)\n", me.Email, me.OfficeName, me.Info.Username)

    page, _ := c.GetDashboard(context.Background())
    fmt.Printf("dashboard title=%q bytes=%d\n", page.Title, page.ContentBytes)
}
```

## Supported operations (v0.3)

| Area      | Methods                                                                                  |
|-----------|------------------------------------------------------------------------------------------|
| Auth      | `Login`, `GetMe`, `AuthSnapshot`                                                          |
| Pages     | `GetDashboard`, `GetPath`, `GetJSON`                                                      |
| Data API  | `Request`, `RequestJSON` (generic — **any** endpoint)                                     |
| Contacts  | `ListContacts`, `GetContactRatingCounts`                                                  |
| Dashboard | `GetAgentNotifications`, `GetShowingCounts`, `GetOpenHouseLinks`, `GetQuickLinkBanners`   |
| Search    | `GlobalSearch`                                                                            |
| Market    | `GetMarketWatch`, `GetMarketWatchAreas`                                                   |
| Comms     | `GetCommunications`                                                                       |
| Settings  | `GetSettings`                                                                             |
| Write     | `LogUserActivity` (self-scoped activity log)                                              |

## Data API — host & shape

The MLS data API is on `www.themls.com` (same host as login — **not** a
separate subdomain) under ASP.NET Web API prefixes:

```
/{Area}API/api/{Controller}/{Action}[/{param}]
```

Most list/search actions are **POST with a JSON body**; some getters are GET
with the agent id in the path. **MLS-AUTH alone authenticates** the API
(MLS-EXP is sent for parity). Use `Request` / `RequestJSON` (or the
`themls_request` MCP tool) for anything not yet wrapped in a typed method.

### Endpoint catalog (discovered via the MemberDashboard bundles)

| Area prefix              | Example routes                                                                 |
|--------------------------|--------------------------------------------------------------------------------|
| `ContactsAPI`            | `/api/Contacts/GetContacts/{agentId}` (POST), `/api/Export/ExportContacts`, `/api/Dashboards/SendActivation` (write) |
| `MemberDashboardAPI`     | `/api/Agent/GetAgentNotifications/{agentId}`, `/api/MemberInfo/GetMemberWidget`, `/api/MyListedProperties/...`, `/api/OpenHouse/GetOpenHouseLinks`, `/api/ByAppointment/GetShowingPortletCounts` |
| `DashboardsAPI`          | `/api/Dashboards/GetFavoriteCount`, `/GetMaybeCount`, `/GetRejectedCount`, `/api/DashboardsSetting/GetSearchSetting` |
| `MLSListingAPI`          | `/api/Search/GetRecentSearches`, `/api/report/GetGalleryReportData`            |
| `MLSListingSearchAPI`    | `/api/SearchDataField/GetMlsnumsBySavedSearchID/{id}`, `/api/AgentOptions/GetMlsId` |
| `MLSSettingsAPI`         | `/api/settings/GetSettingsByAgent`, `/api/settings/Save` (write)               |
| `ReportsAPI`             | `/api/ReportData/GetReportData`, `/api/CartManager/...`, `/api/reports/GenericAction` |
| `CommTrackerAPI`         | `/api/Communication/GetCommunicationByAgent` (POST)                            |
| `CLAWAPI`                | `/api/GlobalSearch/MultiSearch` (POST), `/api/MarketWatch/GetMarketWatch`      |
| `ReverseProspectingAPI`  | `/api/listing/ReverseProspectingBulkUpdateSMT` (write)                         |

> Exact request bodies for POST endpoints are captured per-endpoint from the
> SPA / a HAR. `GetContacts` and `GetAgentNotifications` are modeled; the rest
> are reachable today via `themls_request` and will be typed as their bodies
> are captured.

## TODO — endpoints to model with typed parsers

- [ ] Capture POST bodies + type: `CLAWAPI/GlobalSearch/MultiSearch`,
      `CommTrackerAPI/.../GetCommunicationByAgent`, `MLSListingAPI/report/GetGalleryReportData`,
      `ReportsAPI/ReportData/GetReportData` (listing detail), saved searches.
- [ ] Typed listing search by MLS# / criteria and listing detail JSON.
- [ ] RESO Web API path — if/when Margie can request a RESO key from CLAW,
      swap to typed OData (`Property`, `Member`, `Office`, `Media`, `OpenHouse`).

## MCP tools

All prefixed `themls_`. `request` is the universal primitive (any endpoint);
typed tools wrap verified flows.

| Tool                       | Kind | Description                                                        |
|----------------------------|------|--------------------------------------------------------------------|
| `themls_login`             | read | Authenticate; cache MLS-AUTH.                                      |
| `themls_get_dashboard`     | read | Normalized `/MemberDashboard` snapshot.                            |
| `themls_get_path`          | read | Raw HTML of any authenticated path.                               |
| `themls_get_json`          | read | GET + parse JSON (most data endpoints are POST — prefer `request`).|
| `themls_request`           | r/w  | Call any data API path (GET or POST+body). Endpoint catalog above. |
| `themls_list_contacts`     | read | Agent contacts/clients (paged, searchable).                        |
| `themls_get_contact_rating_counts` | read | A contact's favorite/maybe/rejected listing counts.       |
| `themls_get_notifications` | read | MemberDashboard notifications.                                     |
| `themls_get_showings`      | read | Showing/appointment portlet counts.                                |
| `themls_get_open_houses`   | read | Open-house links.                                                  |
| `themls_get_quicklinks`    | read | MemberDashboard quick-link banners.                                |
| `themls_get_market_watch`  | read | Market-watch feed (price/status changes by area).                  |
| `themls_get_market_watch_areas` | read | Watched area ids.                                            |
| `themls_global_search`     | read | Global search (areas, agents, offices, MLS#, address).             |
| `themls_get_communications`| read | Sent communications (subject, recipient, MLS#s).                   |
| `themls_get_settings`      | read | Saved display/report settings.                                     |
| `themls_log_user_activity` | write| Self-scoped activity-log write (connectivity/write check).         |

## Tested status

Validated live against `www.themls.com` on 2026-06-03 (agent `C144326`) via
the real Go client (`api_live_test.go`). All ✅ below executed successfully.

| Tool / method                       | Status         | Evidence                                  |
|--------------------------------------|----------------|-------------------------------------------|
| `request` / `Request` (generic)      | ✅ Fully tested | GET 200, 25 bytes                         |
| `list_contacts`                      | ✅ Fully tested | 3 contacts                                |
| `get_contact_rating_counts`          | ✅ Fully tested | fav/maybe/rej returned                    |
| `get_notifications`                  | ✅ Fully tested | `Code=200`                                |
| `get_settings`                       | ✅ Fully tested | 37 settings                               |
| `get_showings`                       | ✅ Fully tested | 200                                       |
| `get_open_houses`                    | ✅ Fully tested | 200                                       |
| `get_quicklinks`                     | ✅ Fully tested | 200                                       |
| `get_market_watch` / `_areas`        | ✅ Fully tested | 200 (price/status change feed)            |
| `global_search`                      | ✅ Fully tested | 200 (categorized results)                 |
| `get_communications`                 | ✅ Fully tested | 3 comms                                   |
| `log_user_activity` (write)          | ✅ Fully tested | 200 (self-scoped write)                   |
| `login` / `get_me`                   | ⚠️ Untested     | Pre-existing; not re-run                  |
| `get_dashboard` / `_path` / `_json`  | ⚠️ Untested     | Pre-existing; `get_json` reworked         |
| Listing detail (`ReportData/GetReportData`) | 🟡 Partial | Endpoint found; needs report-request body (HAR of opening a listing). Reachable via `request`. |
| Writes: `SendActivation`, `settings/Save`, `ReverseProspecting` | ⛔ Not tested | Reachable via `request`; not fired (side effects). |

A gated live smoke test lives in `api_live_test.go` (set `THEMLS_AUTH_COOKIE`,
`THEMLS_AGENT_ID`); it skips when unset. Run: `go test -run TestLive ./`.

## MCP server

```bash
go install github.com/teslashibe/themls-go/cmd/themls-mcp@latest
```

Register with Cursor:

```json
{
  "mcpServers": {
    "themls": { "command": "/Users/you/go/bin/themls-mcp" }
  }
}
```

## License

Private. Internal use only.
