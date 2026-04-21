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

## Zero Dependencies

stdlib only. No external packages.
