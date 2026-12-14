// Package piadapter builds the pi-mcp-adapter configuration through which a
// Pi agent reaches its case MCP server.
package piadapter

import "path/filepath"

// FileName is the adapter configuration file in the Pi agent directory.
// Adapter 3.0.0 and later treat .mcp.json in the working directory as a
// project file and skip unapproved project servers in print mode.
const FileName = "mcp-adapter.json"

// BuiltinMCPDisabled is the Pi settings extensions entry that turns off Pi's
// built-in MCP extension, which the adapter replaces.
const BuiltinMCPDisabled = "-builtin:mcp"

// OutputMaxBytes is the adapter's output guard limit.  The adapter cuts a
// larger result and saves the whole result to a file.
const OutputMaxBytes = 128 * 1024

// Path returns the adapter configuration path in a Pi agent directory.
func Path(agentDir string) string {
	return filepath.Join(agentDir, FileName)
}

// Config returns the adapter configuration for one case server.  directTools
// registers each case tool as a Pi tool with the server's input schema, so
// the model passes typed arguments.  Through the adapter's mcp proxy tool,
// whose args may be a JSON string, models break the string's escaping.  The
// case servers put the whole result in the text content, so
// appendStructuredContent false stops a second copy.  An empty token omits
// the Authorization header.
func Config(server, url, token string) map[string]any {
	return document(map[string]any{server: caseEntry(url, token)})
}

// BrowserServer names the Playwright MCP server in a Pi lawyer's adapter
// configuration.
const BrowserServer = "browser"

// LawyerConfig returns Config plus the Playwright MCP server, which drives
// the Chromium installed in adj's Pi image.  toolPrefix none keeps
// Playwright's browser_* tool names.  lazy-keep-alive starts the server on
// the first browser call and keeps its pages until the session ends.
// inheritEnv false keeps provider credentials out of the server process.
func LawyerConfig(server, url, token string) map[string]any {
	return document(map[string]any{
		server: caseEntry(url, token),
		BrowserServer: map[string]any{
			"command":     "playwright-mcp",
			"args":        []string{"--headless", "--no-sandbox", "--isolated", "--caps", "pdf", "--executable-path", "/usr/bin/chromium"},
			"lifecycle":   "lazy-keep-alive",
			"directTools": true,
			"toolPrefix":  "none",
			"inheritEnv":  false,
		},
	})
}

func caseEntry(url, token string) map[string]any {
	entry := map[string]any{
		"url":                     url,
		"lifecycle":               "keep-alive",
		"directTools":             true,
		"appendStructuredContent": false,
	}
	if token != "" {
		entry["headers"] = map[string]string{"Authorization": "Bearer " + token}
	}
	return entry
}

func document(servers map[string]any) map[string]any {
	return map[string]any{
		"settings": map[string]any{
			"allowInstall":        false,
			"namespaceProxyTools": false,
			"outputGuard":         map[string]any{"maxBytes": OutputMaxBytes},
		},
		"mcpServers": servers,
	}
}
