package mcp_test

import (
	"reflect"
	"strings"
	"testing"

	"github.com/teslashibe/mcptool"
	redditviral "github.com/teslashibe/redditviral-go"
	rvmcp "github.com/teslashibe/redditviral-go/mcp"
)

// TestEveryScorerMethodIsWrappedOrExcluded fails when a new exported method
// is added to *redditviral.Scorer without either being wrapped by an MCP
// tool or being added to rvmcp.Excluded with a reason. This is the drift-
// prevention mechanism: keeping the MCP surface in lockstep with the
// package API is enforced by CI rather than convention.
func TestEveryScorerMethodIsWrappedOrExcluded(t *testing.T) {
	rep := mcptool.Coverage(
		reflect.TypeOf(&redditviral.Scorer{}),
		rvmcp.Provider{}.Tools(),
		rvmcp.Excluded,
	)
	if len(rep.Missing) > 0 {
		t.Fatalf("methods missing MCP exposure (add a tool or list in excluded.go): %v", rep.Missing)
	}
	if len(rep.UnknownExclusions) > 0 {
		t.Fatalf("excluded.go references methods that don't exist on *Scorer (rename?): %v", rep.UnknownExclusions)
	}
	if len(rep.Wrapped)+len(rep.Excluded) == 0 {
		t.Fatal("no wrapped or excluded methods detected — coverage helper is mis-configured")
	}
}

// TestToolsValidate verifies every tool has a non-empty name in canonical
// snake_case form, a description within length limits, and a non-nil
// Invoke + InputSchema.
func TestToolsValidate(t *testing.T) {
	if err := mcptool.ValidateTools(rvmcp.Provider{}.Tools()); err != nil {
		t.Fatal(err)
	}
}

// TestPlatformName guards against accidental rebrands.
func TestPlatformName(t *testing.T) {
	if got := (rvmcp.Provider{}).Platform(); got != "redditviral" {
		t.Errorf("Platform() = %q, want redditviral", got)
	}
}

// TestToolsHaveRedditviralPrefix encodes the per-platform naming
// convention.
func TestToolsHaveRedditviralPrefix(t *testing.T) {
	const prefix = "redditviral_"
	for _, tool := range (rvmcp.Provider{}).Tools() {
		if !strings.HasPrefix(tool.Name, prefix) {
			t.Errorf("tool %q lacks %q prefix", tool.Name, prefix)
		}
	}
}
