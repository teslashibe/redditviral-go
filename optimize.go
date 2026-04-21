package redditviral

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
)

type optimizeOptions struct {
	maxIterations  int
	targetScore    int
	tone           string
	audience       string
	subreddit      string
	constraints    []string
	preserveIntent bool
}

// OptimizeOption configures Optimize/OptimizePost.
type OptimizeOption func(*optimizeOptions)

// WithMaxIterations sets max LLM rewrite attempts. Default: 3.
func WithMaxIterations(n int) OptimizeOption {
	return func(o *optimizeOptions) {
		if n > 0 {
			o.maxIterations = n
		}
	}
}

// WithTargetScore sets early-stop threshold (0-100). Default: 80.
func WithTargetScore(score int) OptimizeOption {
	return func(o *optimizeOptions) {
		if score > 0 && score <= 100 {
			o.targetScore = score
		}
	}
}

// WithTone constrains the voice (e.g. "casual", "technical").
func WithTone(tone string) OptimizeOption {
	return func(o *optimizeOptions) { o.tone = tone }
}

// WithAudience sets the target audience.
func WithAudience(audience string) OptimizeOption {
	return func(o *optimizeOptions) { o.audience = audience }
}

// WithSubreddit tells the LLM which subreddit to optimize for.
func WithSubreddit(sub string) OptimizeOption {
	return func(o *optimizeOptions) { o.subreddit = sub }
}

// WithConstraints adds hard constraints.
func WithConstraints(constraints ...string) OptimizeOption {
	return func(o *optimizeOptions) { o.constraints = append(o.constraints, constraints...) }
}

// WithPreserveIntent toggles intent preservation. Default: true.
func WithPreserveIntent(preserve bool) OptimizeOption {
	return func(o *optimizeOptions) { o.preserveIntent = preserve }
}

func defaultOptimizeOptions() optimizeOptions {
	return optimizeOptions{
		maxIterations:  3,
		targetScore:    80,
		preserveIntent: true,
	}
}

// Optimize rewrites a title iteratively using an LLM.
func (s *Scorer) Optimize(ctx context.Context, title string, opts ...OptimizeOption) (*OptimizeResult, error) {
	return s.OptimizePost(ctx, Post{Title: title}, opts...)
}

// OptimizePost rewrites a structured post iteratively.
func (s *Scorer) OptimizePost(ctx context.Context, post Post, opts ...OptimizeOption) (*OptimizeResult, error) {
	if s.provider == nil {
		return nil, ErrNoLLMProvider
	}
	if strings.TrimSpace(post.Title) == "" {
		return nil, ErrEmptyTitle
	}

	options := defaultOptimizeOptions()
	for _, o := range opts {
		o(&options)
	}

	original := scorePost(post, nil, s.weights, s.normalizer)
	result := &OptimizeResult{Original: original}
	best := Iteration{Number: 0, Title: post.Title, Body: post.Body, Score: original, Reasoning: "original"}

	current := post
	currentScore := original

	for i := 1; i <= options.maxIterations; i++ {
		if err := ctx.Err(); err != nil {
			result.Best = best
			return result, fmt.Errorf("%w: %v", ErrContextCanceled, err)
		}
		if currentScore.Score >= options.targetScore && i > 1 {
			break
		}

		prompt := buildPrompt(promptInput{
			post: current, result: currentScore, iteration: i, options: options,
		})

		completion, err := s.provider.Complete(ctx, prompt)
		if err != nil {
			result.Best = best
			return result, fmt.Errorf("%w: iteration %d: %v", ErrLLMFailed, i, err)
		}

		title, body, reasoning, parseErr := parseResponse(completion)
		if parseErr != nil {
			result.Best = best
			return result, fmt.Errorf("%w: iteration %d: %v", ErrLLMParseFailed, i, parseErr)
		}

		newPost := current
		newPost.Title = title
		if body != "" {
			newPost.Body = body
		}
		newScore := scorePost(newPost, nil, s.weights, s.normalizer)

		iter := Iteration{
			Number: i, Title: title, Body: newPost.Body,
			Score: newScore, Reasoning: reasoning,
		}
		result.Iterations = append(result.Iterations, iter)

		if newScore.Score > best.Score.Score {
			best = iter
		}

		current = newPost
		currentScore = newScore

		if newScore.Score >= options.targetScore {
			break
		}
	}

	result.Best = best
	if best.Score.Score < options.targetScore && len(result.Iterations) >= options.maxIterations {
		return result, ErrMaxIterations
	}
	return result, nil
}

func parseResponse(completion string) (title, body, reasoning string, err error) {
	completion = strings.TrimSpace(completion)
	if completion == "" {
		return "", "", "", errors.New("empty completion")
	}

	jsonStr := extractJSON(completion)
	if jsonStr == "" {
		return "", "", "", fmt.Errorf("no JSON object found")
	}

	var resp struct {
		Title     string `json:"title"`
		Body      string `json:"body"`
		Reasoning string `json:"reasoning"`
	}
	if err := json.Unmarshal([]byte(jsonStr), &resp); err != nil {
		return "", "", "", fmt.Errorf("json unmarshal: %w", err)
	}
	if strings.TrimSpace(resp.Title) == "" {
		return "", "", "", errors.New("response missing 'title' field")
	}
	return resp.Title, resp.Body, resp.Reasoning, nil
}

func extractJSON(s string) string {
	if idx := strings.Index(s, "```"); idx >= 0 {
		rest := s[idx+3:]
		if strings.HasPrefix(rest, "json") {
			rest = rest[4:]
		}
		if end := strings.Index(rest, "```"); end >= 0 {
			s = rest[:end]
		}
	}
	start := strings.Index(s, "{")
	if start < 0 {
		return ""
	}
	depth := 0
	inStr := false
	escape := false
	for i := start; i < len(s); i++ {
		ch := s[i]
		if escape {
			escape = false
			continue
		}
		if inStr {
			if ch == '\\' {
				escape = true
				continue
			}
			if ch == '"' {
				inStr = false
			}
			continue
		}
		switch ch {
		case '"':
			inStr = true
		case '{':
			depth++
		case '}':
			depth--
			if depth == 0 {
				return s[start : i+1]
			}
		}
	}
	return ""
}
