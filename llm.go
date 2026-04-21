package redditviral

import (
	"context"
	"fmt"
	"strings"
)

// LLMProvider is the interface for LLM backends used by Optimize.
type LLMProvider interface {
	Complete(ctx context.Context, prompt string) (string, error)
}

// LLMProviderFunc adapts an ordinary function as an LLMProvider.
type LLMProviderFunc func(ctx context.Context, prompt string) (string, error)

// Complete calls f(ctx, prompt).
func (f LLMProviderFunc) Complete(ctx context.Context, prompt string) (string, error) {
	return f(ctx, prompt)
}

// GeneratePrompt produces a self-contained LLM prompt from a score result.
// Paste into ChatGPT, Claude, Grok, etc. for manual optimization.
func (s *Scorer) GeneratePrompt(result ScoreResult) string {
	return buildPrompt(promptInput{result: result, standalone: true})
}

type promptInput struct {
	post       Post
	result     ScoreResult
	iteration  int
	options    optimizeOptions
	standalone bool
}

func buildPrompt(in promptInput) string {
	var b strings.Builder

	b.WriteString("# Reddit Post Viral Optimizer\n\n")
	b.WriteString("You are an expert at writing Reddit posts that reach the front page. ")
	b.WriteString("Your job is to rewrite the title (and optionally body) to maximize viral potential.\n\n")

	b.WriteString("## How Reddit's algorithm works\n\n")
	b.WriteString("Reddit's Hot ranking formula: `sign × log₁₀(max(|score|, 1)) + seconds / 45000`\n\n")
	b.WriteString("Key facts:\n")
	b.WriteString("- **First 10 upvotes = next 100** (logarithmic compression)\n")
	b.WriteString("- **Every 12.5 hours** of age costs 1 full ranking point\n")
	b.WriteString("- **Upvote velocity in the first 30 minutes** determines trajectory\n")
	b.WriteString("- **Comment velocity** is the strongest indirect signal\n")
	b.WriteString("- **Title is ~80% of success** — it determines click-through rate\n")
	b.WriteString("- **Clickbait gets downvoted** on Reddit (opposite of X/Twitter)\n")
	b.WriteString("- **Authenticity wins** — personal stories and genuine questions outperform\n\n")

	if in.post.Title != "" {
		b.WriteString("## Current title\n\n")
		b.WriteString("```\n")
		b.WriteString(in.post.Title)
		b.WriteString("\n```\n\n")
	}
	if in.post.Body != "" {
		b.WriteString("## Current body\n\n")
		b.WriteString("```\n")
		body := in.post.Body
		if len(body) > 1000 {
			body = body[:1000] + "\n... (truncated)"
		}
		b.WriteString(body)
		b.WriteString("\n```\n\n")
	}

	b.WriteString(fmt.Sprintf("## Current viral score: %d/100\n\n", in.result.Score))

	if len(in.result.PositiveFactors) > 0 {
		b.WriteString("### What's working\n\n")
		for _, f := range in.result.PositiveFactors {
			b.WriteString("- ")
			b.WriteString(f)
			b.WriteString("\n")
		}
		b.WriteString("\n")
	}

	if len(in.result.NegativeFactors) > 0 {
		b.WriteString("### What's hurting\n\n")
		for _, f := range in.result.NegativeFactors {
			b.WriteString("- ")
			b.WriteString(f)
			b.WriteString("\n")
		}
		b.WriteString("\n")
	}

	if len(in.result.Feedback) > 0 {
		b.WriteString("### Improvements (priority order)\n\n")
		for i, sug := range in.result.Feedback {
			if i >= 8 {
				break
			}
			b.WriteString(fmt.Sprintf("%d. [%s] %s\n", i+1, sug.Impact, sug.Description))
		}
		b.WriteString("\n")
	}

	if in.options.tone != "" || in.options.audience != "" || len(in.options.constraints) > 0 || in.options.subreddit != "" {
		b.WriteString("## Constraints\n\n")
		if in.options.subreddit != "" {
			b.WriteString("- Target subreddit: r/")
			b.WriteString(in.options.subreddit)
			b.WriteString("\n")
		}
		if in.options.tone != "" {
			b.WriteString("- Tone: ")
			b.WriteString(in.options.tone)
			b.WriteString("\n")
		}
		if in.options.audience != "" {
			b.WriteString("- Target audience: ")
			b.WriteString(in.options.audience)
			b.WriteString("\n")
		}
		if in.options.preserveIntent {
			b.WriteString("- Preserve the core message and intent.\n")
		}
		for _, c := range in.options.constraints {
			b.WriteString("- ")
			b.WriteString(c)
			b.WriteString("\n")
		}
		b.WriteString("\n")
	}

	if in.standalone {
		b.WriteString("## Your task\n\n")
		b.WriteString("Rewrite the title (and body if provided) to maximize viral potential on Reddit. ")
		b.WriteString("Then explain what you changed and why.\n")
	} else {
		b.WriteString("## Your task\n\n")
		b.WriteString("Rewrite the title and body to maximize viral potential. Return strict JSON:\n\n")
		b.WriteString("```json\n")
		b.WriteString("{\n")
		b.WriteString("  \"title\": \"<rewritten title>\",\n")
		b.WriteString("  \"body\": \"<rewritten body or empty string if no body>\",\n")
		b.WriteString("  \"reasoning\": \"<2-3 sentences explaining changes>\"\n")
		b.WriteString("}\n")
		b.WriteString("```\n\n")
		b.WriteString("Return ONLY the JSON.\n")
	}

	return b.String()
}
