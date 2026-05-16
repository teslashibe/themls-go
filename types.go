package themls

import "time"

// Auth carries credentials needed to talk to www.themls.com.
//
// Username here is the MLS agent ID (e.g. "C144326" for CLAW/TheMLS).
// Password is the same as the website login. On a successful Login,
// the server issues an MLS-AUTH cookie which we cache on AuthCookie.
type Auth struct {
	Username string
	Password string

	// AuthCookie is the value of the MLS-AUTH cookie issued by
	// /CLAW.Security.AuthServer/Account/Login. Set automatically
	// after Login(); supply manually to skip bootstrap.
	AuthCookie string

	// ExpCookie is the (optional) MLS-EXP metadata cookie value. The
	// site uses this to render a "session expires in N minutes"
	// warning; we capture it for parity and so refresh logic can
	// compute true expiration.
	ExpCookie string
}

// LoginResponse mirrors the JSON envelope returned by
// /CLAW.Security.AuthServer/Account/Login. The website's JS calls
// this an "AccessToken" response.
type LoginResponse struct {
	ExpiresIn  float64 `json:"expires_in"`
	Redirect   string  `json:".redirect"`
	Refresh    string  `json:".refresh"`
	Persistent string  `json:".persistent"`
	Expires    string  `json:".expires"`
	Issued     string  `json:".issued"`
	LoginURI   string  `json:"login_uri"`

	// UserInfo is the raw, serialized JSON string the server returns
	// under "user_info". Parsed eagerly into User on the Client side.
	UserInfo string `json:"user_info"`
}

// User mirrors the deserialized "user_info" object returned with a
// successful Login response.
type User struct {
	ID            string   `json:"Id"`
	AgentKey      string   `json:"AgentKey"`
	Email         string   `json:"Email"`
	Phone         string   `json:"Phone"`
	Cell          string   `json:"Cell"`
	Fax           string   `json:"Fax"`
	Website       string   `json:"Website"`
	OfficeName    string   `json:"OfficeName"`
	OfficeAddress string   `json:"OfficeAddress"`
	IdentityType  string   `json:"IdentityType"`
	Info          UserInfo `json:"Info"`

	// Expiration is the parsed `.expires` value from the login
	// response, surfaced for callers that want to refresh ahead of
	// the server kicking them.
	Expiration time.Time `json:"expiration,omitempty"`
}

// UserInfo is the nested "Info" block under user_info.
type UserInfo struct {
	Username string `json:"USERNAME"`
	MyMLS    string `json:"MYMLS"`
	Board    string `json:"BOARD"`
	FirmCode string `json:"FIRMCODE"`
	Class    string `json:"CLASS"`
	Access   string `json:"ACCESS"`
	DRE      string `json:"DRE"`
	Status   string `json:"STATUS"`
	Admin    string `json:"ADMIN"`
	Dir      string `json:"DIR"`
	Data     string `json:"DATA"`
	Beta     string `json:"BETA"`
}

// DashboardPage is the normalized envelope for /MemberDashboard.
type DashboardPage struct {
	URL          string `json:"url"`
	StatusCode   int    `json:"status_code"`
	ContentBytes int    `json:"content_bytes"`
	Title        string `json:"title,omitempty"`
}
