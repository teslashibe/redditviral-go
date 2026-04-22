package mcp

// Excluded enumerates exported methods on *redditviral.Scorer that are
// intentionally not exposed via MCP. Each entry must have a non-empty
// reason.
//
// The coverage test in mcp_test.go fails if any exported method on *Scorer
// is neither wrapped by a Tool nor present in this map (or vice-versa: if
// an entry here doesn't correspond to a real method).
//
// When the underlying scorer gains a new method:
//   - prefer to add an MCP tool for it (see score.go / optimize.go /
//     weights.go)
//   - if the method is unsuitable for an agent (internal observability,
//     auth-only helper, etc.), add it here with a reason
//
// redditviral-go currently exposes every scorer method via a tool, so this
// map is empty.
var Excluded = map[string]string{}
