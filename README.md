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

## Supported operations (v0.1)

| Area      | Methods                                          |
|-----------|--------------------------------------------------|
| Auth      | `Login`, `GetMe`, `AuthSnapshot`                 |
| Pages     | `GetDashboard`, `GetPath`                        |
| JSON      | `GetJSON` (DashboardsAPI catch-all reader)       |

## TODO — endpoints to model with typed parsers

- [ ] `/DashboardsAPI/api/Client/...` — JSON dashboard widgets
      (capture via DevTools → Network on a logged-in session)
- [ ] `/MyMLSPortal/Inbox` — typed inbox
- [ ] Search by MLS#, Hotsheet, Saved Searches — these likely live
      under VestaPlus subdomain endpoints
- [ ] RESO Web API path — if/when Margie can request a RESO key from
      CLAW, swap to typed OData (`Property`, `Member`, `Office`,
      `Media`, `OpenHouse`) and deprecate the dashboard scrape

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
