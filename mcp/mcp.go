// Package mcp exposes the redditviral-go [redditviral.Scorer] surface as a
// set of MCP (Model Context Protocol) tools that any host application can
// mount on its own MCP server.
//
// All tools wrap exported methods on *redditviral.Scorer. Each tool is
// defined via [mcptool.Define] so the JSON input schema is reflected from
// the typed input struct — no hand-maintained schemas, no drift.
//
// Usage from a host application:
//
//	import (
//	    "github.com/teslashibe/mcptool"
//	    redditviral "github.com/teslashibe/redditviral-go"
//	    rvmcp "github.com/teslashibe/redditviral-go/mcp"
//	)
//
//	scorer := redditviral.New(redditviral.WithLLMProvider(myProvider))
//	for _, tool := range rvmcp.Provider{}.Tools() {
//	    // register tool with your MCP server, passing scorer as the client
//	    // arg when invoking
//	}
//
// The [Excluded] map documents methods on *Scorer that are intentionally
// not exposed via MCP, with a one-line reason. The coverage test in
// mcp_test.go fails if a new exported method is added without either being
// wrapped by a tool or appearing in [Excluded].
package mcp

import "github.com/teslashibe/mcptool"

// Provider implements [mcptool.Provider] for redditviral-go. The zero value
// is ready to use.
type Provider struct{}

// Platform returns "redditviral".
func (Provider) Platform() string { return "redditviral" }

// Tools returns every redditviral-go MCP tool, in registration order.
func (Provider) Tools() []mcptool.Tool {
	out := make([]mcptool.Tool, 0, len(scoreTools)+len(optimizeTools)+len(weightsTools))
	out = append(out, scoreTools...)
	out = append(out, optimizeTools...)
	out = append(out, weightsTools...)
	return out
}
