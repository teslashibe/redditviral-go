# redditviral-go

Go implementation of Reddit's ranking algorithms. Score draft posts for viral potential, get actionable feedback, and iterate with LLMs to maximize reach.

Based on [Reddit's open-source Hot formula](https://github.com/reddit-archive/reddit/blob/master/r2/r2/lib/db/_sorts.pyx):

```
hot = sign × log₁₀(max(|score|, 1)) + seconds / 45000
```

```
go get github.com/teslashibe/redditviral-go
```

## Quick Start

### Score a Title

```go
import redditviral "github.com/teslashibe/redditviral-go"

scorer := redditviral.New()
result := scorer.Score("What's the most underrated Go library you use daily?")

fmt.Println(result.Score)           // 78 (0-100)
fmt.Println(result.PositiveFactors) // ["Question titles invite comments...", ...]
fmt.Println(result.Feedback)        // actionable suggestions
```

### Score with Body & Metadata

```go
post := redditviral.Post{
    Title:         "I spent 6 months rewriting our backend in Go. Here's what I learned.",
    Body:          "After years of Python, we finally...\n\nTL;DR: ...",
    PostType:      redditviral.PostText,
    SubredditSize: redditviral.SubredditLarge,
}
result := scorer.ScorePost(post)
```

### Score with Author Context

```go
result := scorer.ScoreWithAuthor(post, redditviral.AuthorProfile{
    TotalKarma:       15000,
    AccountAgeDays:   730,
    HasVerifiedEmail: true,
})
```

### LLM-Assisted Optimization

```go
scorer := redditviral.New(redditviral.WithLLMProvider(myProvider))

result, err := scorer.Optimize(ctx, "My draft title",
    redditviral.WithSubreddit("golang"),
    redditviral.WithMaxIterations(3),
    redditviral.WithTargetScore(85),
    redditviral.WithTone("technical"),
)

fmt.Println(result.Best.Title)       // optimized title
fmt.Println(result.Best.Score.Score)  // e.g. 87
```

### Generate a Standalone Prompt

```go
result := scorer.Score("My draft...")
prompt := scorer.GeneratePrompt(result)
// paste into ChatGPT, Claude, Grok
```

## How Reddit's Algorithm Works

Reddit ranking is **time-dominant**:

| Factor | Impact | Detail |
|---|---|---|
| Upvote velocity | Highest | First 10 upvotes = next 100 (logarithmic) |
| Time decay | Highest | 12.5 hours = 1 ranking point lost |
| Comment velocity | High | Drives visibility feedback loop |
| Title quality | Highest (content) | ~80% of click-through rate |
| Upvote ratio | Moderate | <65% ratio gets penalized |
| Account karma/age | Moderate | Gating via AutoModerator |

Key differences from X/Twitter:
- **Clickbait gets punished** (opposite of X)
- **Authenticity wins** — personal stories outperform polished marketing
- **Questions drive comments** — the strongest indirect ranking signal
- **Self-promotion is penalized** — Reddit's 10:1 rule

## MCP support

This package ships an [MCP](https://modelcontextprotocol.io/) tool surface in `./mcp` for use with [`teslashibe/mcptool`](https://github.com/teslashibe/mcptool)-compatible hosts (e.g. [`teslashibe/agent-setup`](https://github.com/teslashibe/agent-setup)). 8 tools cover the full scorer API: title/post/author/batch scoring, LLM-driven optimisation (title and post), standalone prompt generation, and weight inspection.

```go
import (
    "github.com/teslashibe/mcptool"
    redditviral "github.com/teslashibe/redditviral-go"
    rvmcp "github.com/teslashibe/redditviral-go/mcp"
)

scorer := redditviral.New(redditviral.WithLLMProvider(myProvider))
provider := rvmcp.Provider{}
for _, tool := range provider.Tools() {
    // register tool with your MCP server, passing scorer as the
    // opaque client argument when invoking
}
```

A coverage test in `mcp/mcp_test.go` fails if a new exported method is added to `*Scorer` without either being wrapped by an MCP tool or being added to `mcp.Excluded` with a reason — keeping the MCP surface in lockstep with the package API is enforced by CI rather than convention.

## Zero Dependencies

The core scorer is stdlib only. The optional `./mcp` subpackage pulls in `github.com/teslashibe/mcptool` (and its single transitive dep, `github.com/invopop/jsonschema`) for schema reflection.
