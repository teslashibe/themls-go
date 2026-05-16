package mcp

import (
	"context"

	themls "github.com/teslashibe/themls-go"
	"github.com/teslashibe/mcptool"
)

// LoginInput is the typed input for themls_login.
type LoginInput struct{}

func login(ctx context.Context, c *themls.Client, _ LoginInput) (any, error) {
	return c.Login(ctx)
}

// GetMeInput is the typed input for themls_get_me.
type GetMeInput struct{}

func getMe(ctx context.Context, c *themls.Client, _ GetMeInput) (any, error) {
	return c.GetMe(ctx)
}

var authTools = []mcptool.Tool{
	mcptool.Define[*themls.Client, LoginInput](
		"themls_login",
		"Authenticate against www.themls.com (CLAW.Security.AuthServer) using the configured agent id / password. Returns the parsed user envelope and caches MLS-AUTH.",
		"Login",
		login,
	),
	mcptool.Define[*themls.Client, GetMeInput](
		"themls_get_me",
		"Return the authenticated MLS member envelope (AgentKey, Email, OfficeName, DRE, etc.).",
		"GetMe",
		getMe,
	),
}
