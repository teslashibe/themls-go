// Command themls-mcp is a stdio MCP server.
//
// Config: ~/.themls-mcp/config.json
//
//	{
//	  "username": "C144326",
//	  "password": "..."
//	}
//
// Env override: THEMLS_USERNAME, THEMLS_PASSWORD, THEMLS_AUTH_COOKIE.
package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"path/filepath"

	themls "github.com/teslashibe/themls-go"
	tmcp "github.com/teslashibe/themls-go/mcp"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
)

type configFile struct {
	Username   string `json:"username"`
	Password   string `json:"password"`
	AuthCookie string `json:"auth_cookie,omitempty"`
	ExpCookie  string `json:"exp_cookie,omitempty"`
}

func defaultConfigPath() string {
	home, _ := os.UserHomeDir()
	return filepath.Join(home, ".themls-mcp", "config.json")
}

func loadAuth() (themls.Auth, error) {
	var cfg configFile
	data, err := os.ReadFile(defaultConfigPath())
	if err != nil && !os.IsNotExist(err) {
		return themls.Auth{}, fmt.Errorf("read config: %w", err)
	}
	if data != nil {
		if err := json.Unmarshal(data, &cfg); err != nil {
			return themls.Auth{}, fmt.Errorf("parse config: %w", err)
		}
	}
	if v := os.Getenv("THEMLS_USERNAME"); v != "" {
		cfg.Username = v
	}
	if v := os.Getenv("THEMLS_PASSWORD"); v != "" {
		cfg.Password = v
	}
	if v := os.Getenv("THEMLS_AUTH_COOKIE"); v != "" {
		cfg.AuthCookie = v
	}
	if v := os.Getenv("THEMLS_EXP_COOKIE"); v != "" {
		cfg.ExpCookie = v
	}
	if cfg.AuthCookie == "" && (cfg.Username == "" || cfg.Password == "") {
		return themls.Auth{}, fmt.Errorf(
			"themls credentials not found. Set THEMLS_USERNAME+THEMLS_PASSWORD "+
				"(or THEMLS_AUTH_COOKIE), or fill %s.", defaultConfigPath())
	}
	return themls.Auth{
		Username:   cfg.Username,
		Password:   cfg.Password,
		AuthCookie: cfg.AuthCookie,
		ExpCookie:  cfg.ExpCookie,
	}, nil
}

func main() {
	log.SetOutput(os.Stderr)
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "themls-mcp:", err)
		os.Exit(1)
	}
}

func run() error {
	auth, err := loadAuth()
	if err != nil {
		return err
	}
	client, err := themls.New(auth)
	if err != nil {
		return fmt.Errorf("init client: %w", err)
	}
	s := server.NewMCPServer("themls-mcp", "0.1.0", server.WithToolCapabilities(true))
	for _, t := range (tmcp.Provider{}).Tools() {
		t := t
		rawSchema, err := json.Marshal(t.InputSchema)
		if err != nil {
			return fmt.Errorf("marshal schema for %s: %w", t.Name, err)
		}
		tool := mcp.NewToolWithRawSchema(t.Name, t.Description, rawSchema)
		s.AddTool(tool, func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			raw, err := json.Marshal(req.Params.Arguments)
			if err != nil {
				return mcp.NewToolResultError(err.Error()), nil
			}
			result, invokeErr := t.Invoke(ctx, client, raw)
			if invokeErr != nil {
				return mcp.NewToolResultError(invokeErr.Error()), nil
			}
			out, err := json.Marshal(result)
			if err != nil {
				return mcp.NewToolResultError(err.Error()), nil
			}
			return mcp.NewToolResultText(string(out)), nil
		})
	}
	return server.ServeStdio(s)
}
