package mcp

import (
	"context"

	"github.com/teslashibe/mcptool"
	redditviral "github.com/teslashibe/redditviral-go"
)

// OptimizeOptions are the shared LLM-rewrite knobs for redditviral_optimize
// and redditviral_optimize_post. They map one-to-one to the package's
// functional options ([redditviral.WithMaxIterations] et al.).
type OptimizeOptions struct {
	MaxIterations  int      `json:"max_iterations,omitempty" jsonschema:"description=maximum LLM rewrite attempts,minimum=1,maximum=10,default=3"`
	TargetScore    int      `json:"target_score,omitempty" jsonschema:"description=early-stop threshold (0-100),minimum=1,maximum=100,default=80"`
	Tone           string   `json:"tone,omitempty" jsonschema:"description=voice constraint (e.g. casual, technical, professional)"`
	Audience       string   `json:"audience,omitempty" jsonschema:"description=target audience description"`
	Subreddit      string   `json:"subreddit,omitempty" jsonschema:"description=target subreddit (without r/ prefix); guides the LLM's tone"`
	Constraints    []string `json:"constraints,omitempty" jsonschema:"description=hard constraints the LLM must respect"`
	PreserveIntent bool     `json:"preserve_intent,omitempty" jsonschema:"description=if true the LLM keeps the original message and intent (default true)"`
}

func (o OptimizeOptions) toOptions() []redditviral.OptimizeOption {
	var opts []redditviral.OptimizeOption
	if o.MaxIterations > 0 {
		opts = append(opts, redditviral.WithMaxIterations(o.MaxIterations))
	}
	if o.TargetScore > 0 {
		opts = append(opts, redditviral.WithTargetScore(o.TargetScore))
	}
	if o.Tone != "" {
		opts = append(opts, redditviral.WithTone(o.Tone))
	}
	if o.Audience != "" {
		opts = append(opts, redditviral.WithAudience(o.Audience))
	}
	if o.Subreddit != "" {
		opts = append(opts, redditviral.WithSubreddit(o.Subreddit))
	}
	if len(o.Constraints) > 0 {
		opts = append(opts, redditviral.WithConstraints(o.Constraints...))
	}
	opts = append(opts, redditviral.WithPreserveIntent(o.PreserveIntent))
	return opts
}

// OptimizeInput is the typed input for redditviral_optimize.
type OptimizeInput struct {
	Title string `json:"title" jsonschema:"description=draft title to rewrite (required),required"`
	OptimizeOptions
}

func optimize(ctx context.Context, s *redditviral.Scorer, in OptimizeInput) (any, error) {
	return s.Optimize(ctx, in.Title, in.OptimizeOptions.toOptions()...)
}

// OptimizePostInput is the typed input for redditviral_optimize_post.
type OptimizePostInput struct {
	Post PostInput `json:"post" jsonschema:"description=structured draft post to rewrite (required),required"`
	OptimizeOptions
}

func optimizePost(ctx context.Context, s *redditviral.Scorer, in OptimizePostInput) (any, error) {
	return s.OptimizePost(ctx, in.Post.toPost(), in.OptimizeOptions.toOptions()...)
}

// GeneratePromptInput is the typed input for redditviral_generate_prompt.
// The handler scores the post internally, then asks the scorer to render
// the standalone LLM prompt — agents only need to provide the post.
type GeneratePromptInput struct {
	PostInput
}

func generatePrompt(_ context.Context, s *redditviral.Scorer, in GeneratePromptInput) (any, error) {
	result := s.ScorePost(in.toPost())
	return map[string]any{"prompt": s.GeneratePrompt(result), "score": result.Score}, nil
}

var optimizeTools = []mcptool.Tool{
	mcptool.Define[*redditviral.Scorer, OptimizeInput](
		"redditviral_optimize",
		"Iteratively rewrite a Reddit title with the configured LLM provider to maximise viral score",
		"Optimize",
		optimize,
	),
	mcptool.Define[*redditviral.Scorer, OptimizePostInput](
		"redditviral_optimize_post",
		"Iteratively rewrite a structured Reddit post with the configured LLM provider",
		"OptimizePost",
		optimizePost,
	),
	mcptool.Define[*redditviral.Scorer, GeneratePromptInput](
		"redditviral_generate_prompt",
		"Render a self-contained LLM optimisation prompt for a Reddit post (paste into ChatGPT, Claude, Grok)",
		"GeneratePrompt",
		generatePrompt,
	),
}
