// Package mcp exposes themls-go as a set of MCP tools.
package mcp

import "github.com/teslashibe/mcptool"

// Provider implements [mcptool.Provider] for themls-go.
type Provider struct{}

// Platform returns "themls".
func (Provider) Platform() string { return "themls" }

// Tools returns every MCP tool, in registration order.
func (Provider) Tools() []mcptool.Tool {
	out := make([]mcptool.Tool, 0, len(authTools)+len(pageTools)+len(apiTools)+len(endpointTools))
	out = append(out, authTools...)
	out = append(out, pageTools...)
	out = append(out, apiTools...)
	out = append(out, endpointTools...)
	return out
}
