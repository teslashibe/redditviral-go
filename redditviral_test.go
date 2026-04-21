package redditviral

import (
	"context"
	"fmt"
	"strings"
	"testing"
)

func TestScoreEmptyTitle(t *testing.T) {
	s := New()
	result := s.Score("")
	if result.Score != 0 {
		t.Errorf("empty title: want 0, got %d", result.Score)
	}
}

func TestScoreHighQualityTitle(t *testing.T) {
	s := New()
	result := s.Score("I spent 3 years building a side project. Here's what I learned about burnout — what's your experience?")
	if result.Score < 60 {
		t.Errorf("high-quality title should score ≥60, got %d (raw=%.2f)", result.Score, result.RawScore)
	}
}

func TestScoreQuestionTitle(t *testing.T) {
	s := New()
	result := s.Score("What's the most underrated Go library you use daily?")
	has := false
	for _, sig := range result.Signals {
		if sig.Name == "question_title" {
			has = true
			break
		}
	}
	if !has {
		t.Error("should detect question_title signal")
	}
}

func TestScorePersonalExperience(t *testing.T) {
	s := New()
	result := s.Score("I just migrated our entire infrastructure to Kubernetes. AMA.")
	has := false
	for _, sig := range result.Signals {
		if sig.Name == "personal_experience" {
			has = true
			break
		}
	}
	if !has {
		t.Error("should detect personal_experience signal")
	}
}

func TestScoreClickbaitPenalty(t *testing.T) {
	s := New()
	result := s.Score("You won't believe what this developer discovered about Go performance!")
	has := false
	for _, sig := range result.Signals {
		if sig.Name == "clickbait_title" {
			has = true
			break
		}
	}
	if !has {
		t.Error("should detect clickbait_title signal")
	}
	if len(result.NegativeFactors) == 0 {
		t.Error("clickbait should have negative factors")
	}
}

func TestScoreAllCaps(t *testing.T) {
	s := New()
	result := s.Score("WHY DOES NOBODY TALK ABOUT THIS INSANE GO FEATURE")
	has := false
	for _, sig := range result.Signals {
		if sig.Name == "all_caps_title" {
			has = true
			break
		}
	}
	if !has {
		t.Error("should detect all_caps_title signal")
	}
}

func TestScoreSelfPromotion(t *testing.T) {
	s := New()
	result := s.ScorePost(Post{
		Title: "Check out my new product for developers",
		Body:  "I just launched my new tool, subscribe to my youtube channel for more!",
	})
	has := false
	for _, sig := range result.Signals {
		if sig.Name == "self_promotion" {
			has = true
			break
		}
	}
	if !has {
		t.Error("should detect self_promotion signal")
	}
}

func TestScoreSpamPatterns(t *testing.T) {
	s := New()
	result := s.Score("Upvote if you agree! Free money in DMs!")
	has := false
	for _, sig := range result.Signals {
		if sig.Name == "spam_patterns" {
			has = true
			break
		}
	}
	if !has {
		t.Error("should detect spam_patterns signal")
	}
}

func TestScoreWithBody(t *testing.T) {
	s := New()
	textOnly := s.ScorePost(Post{Title: "I rebuilt our API in Go"})
	withBody := s.ScorePost(Post{
		Title:    "I rebuilt our API in Go",
		Body:     "After 2 years of maintaining a Django monolith, I finally made the switch.\n\nHere's what happened:\n\n- Latency dropped 10x\n- Memory usage cut by 80%\n- Developer happiness went way up\n\nTL;DR: Worth it if your team is ready.\n\nWhat's your experience migrating to Go?",
		PostType: PostText,
	})
	if withBody.Score <= textOnly.Score {
		t.Errorf("post with quality body (%d) should outscore title-only (%d)", withBody.Score, textOnly.Score)
	}
}

func TestScoreWithAuthor(t *testing.T) {
	s := New()
	post := Post{Title: "What's your favorite IDE for Go development?"}
	noAuthor := s.ScorePost(post)
	highKarma := s.ScoreWithAuthor(post, AuthorProfile{
		TotalKarma:       50000,
		AccountAgeDays:   1000,
		HasVerifiedEmail: true,
	})
	if highKarma.Score < noAuthor.Score {
		t.Errorf("high-karma author (%d) should score ≥ no author (%d)", highKarma.Score, noAuthor.Score)
	}
}

func TestScoreNewAccountPenalty(t *testing.T) {
	s := New()
	post := Post{Title: "Just started learning Go, any tips?"}
	result := s.ScoreWithAuthor(post, AuthorProfile{
		TotalKarma:     10,
		AccountAgeDays: 5,
	})
	hasNewAcct := false
	for _, sig := range result.Signals {
		if sig.Name == "new_account" {
			hasNewAcct = true
			break
		}
	}
	if !hasNewAcct {
		t.Error("should detect new_account signal")
	}
}

func TestScoreBatch(t *testing.T) {
	s := New()
	results := s.ScoreBatch([]Post{
		{Title: "ok"},
		{Title: "What's the most counterintuitive thing about Go concurrency?"},
		{Title: "UPVOTE IF YOU AGREE FOLLOW ME"},
	})
	if len(results) != 3 {
		t.Fatalf("want 3 results, got %d", len(results))
	}
	if results[1].Score <= results[0].Score {
		t.Errorf("quality (%d) should beat minimal (%d)", results[1].Score, results[0].Score)
	}
}

func TestScoreRange(t *testing.T) {
	s := New()
	titles := []string{
		"",
		"ok",
		"Go is cool",
		"What do you think about Go generics?",
		"I spent 6 months building a distributed system in Go. After 3 years of Python, here's what surprised me most — what's your experience?",
	}
	for _, title := range titles {
		result := s.Score(title)
		if result.Score < 0 || result.Score > 100 {
			t.Errorf("score %d out of range for %q", result.Score, title)
		}
	}
}

func TestScoreFeedbackPresent(t *testing.T) {
	s := New()
	result := s.Score("test")
	if len(result.Feedback) == 0 {
		t.Error("low-score post should have feedback")
	}
}

func TestCustomWeights(t *testing.T) {
	w := DefaultWeights()
	w.TitleQuality = 10.0
	s := New(WithWeights(w))
	result := s.Score("What's the biggest lesson you learned building in Go?")

	sDefault := New()
	resultDefault := sDefault.Score("What's the biggest lesson you learned building in Go?")

	if result.RawScore <= resultDefault.RawScore {
		t.Errorf("custom weight should produce higher raw score")
	}
}

func TestCustomNormalizer(t *testing.T) {
	s := New(WithScoreNormalizer(func(raw float64) int { return 42 }))
	result := s.Score("anything")
	if result.Score != 42 {
		t.Errorf("custom normalizer: want 42, got %d", result.Score)
	}
}

func TestGeneratePrompt(t *testing.T) {
	s := New()
	result := s.Score("My draft Reddit post title")
	prompt := s.GeneratePrompt(result)
	if !strings.Contains(prompt, "Reddit") {
		t.Error("prompt should mention Reddit")
	}
	if !strings.Contains(prompt, "45000") {
		t.Error("prompt should include algorithm constants")
	}
}

func TestPostTypeString(t *testing.T) {
	tests := []struct {
		p    PostType
		want string
	}{
		{PostText, "text"},
		{PostLink, "link"},
		{PostImage, "image"},
		{PostVideo, "video"},
		{PostPoll, "poll"},
		{PostCrosspost, "crosspost"},
	}
	for _, tt := range tests {
		if got := tt.p.String(); got != tt.want {
			t.Errorf("PostType(%d).String() = %q, want %q", tt.p, got, tt.want)
		}
	}
}

func TestSubredditSizeString(t *testing.T) {
	tests := []struct {
		s    SubredditSize
		want string
	}{
		{SubredditMicro, "micro"},
		{SubredditSmall, "small"},
		{SubredditMedium, "medium"},
		{SubredditLarge, "large"},
		{SubredditMega, "mega"},
	}
	for _, tt := range tests {
		if got := tt.s.String(); got != tt.want {
			t.Errorf("SubredditSize(%d).String() = %q, want %q", tt.s, got, tt.want)
		}
	}
}

// === LLM/Optimize tests ===

type mockLLM struct {
	responses []string
	calls     int
}

func (m *mockLLM) Complete(_ context.Context, _ string) (string, error) {
	if m.calls >= len(m.responses) {
		return "", fmt.Errorf("no more mock responses")
	}
	resp := m.responses[m.calls]
	m.calls++
	return resp, nil
}

func TestOptimizeNoProvider(t *testing.T) {
	s := New()
	_, err := s.Optimize(context.Background(), "hello")
	if err != ErrNoLLMProvider {
		t.Errorf("want ErrNoLLMProvider, got %v", err)
	}
}

func TestOptimizeEmptyTitle(t *testing.T) {
	s := New(WithLLMProvider(&mockLLM{}))
	_, err := s.Optimize(context.Background(), "")
	if err != ErrEmptyTitle {
		t.Errorf("want ErrEmptyTitle, got %v", err)
	}
}

func TestOptimizeSuccess(t *testing.T) {
	mock := &mockLLM{
		responses: []string{
			`{"title": "After 3 years of Python, I finally rewrote our entire API in Go. Here's what surprised me — what's your experience?", "body": "", "reasoning": "Added personal angle and question hook"}`,
		},
	}
	s := New(WithLLMProvider(mock))
	result, err := s.Optimize(context.Background(), "Rewrote our API in Go",
		WithMaxIterations(1), WithTargetScore(95),
	)
	if err == nil {
		if result.Best.Title == "" {
			t.Error("best title should not be empty")
		}
	} else if err != ErrMaxIterations {
		t.Errorf("unexpected error: %v", err)
	}
}

func TestOptimizeCancelledContext(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	s := New(WithLLMProvider(&mockLLM{responses: []string{`{"title":"hi","reasoning":"t"}`}}))
	_, err := s.Optimize(ctx, "test")
	if err == nil || !strings.Contains(err.Error(), "context canceled") {
		t.Errorf("want context canceled, got %v", err)
	}
}

func TestExtractJSON(t *testing.T) {
	tests := []struct {
		name, input, want string
	}{
		{"bare", `{"title":"hi"}`, `{"title":"hi"}`},
		{"fenced", "```json\n{\"title\":\"hi\"}\n```", `{"title":"hi"}`},
		{"none", "no json", ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := extractJSON(tt.input); got != tt.want {
				t.Errorf("got %q, want %q", got, tt.want)
			}
		})
	}
}

func TestLLMProviderFunc(t *testing.T) {
	called := false
	fn := LLMProviderFunc(func(ctx context.Context, prompt string) (string, error) {
		called = true
		return `{"title":"optimized","reasoning":"test"}`, nil
	})
	s := New(WithLLMProvider(fn))
	_, _ = s.Optimize(context.Background(), "test", WithMaxIterations(1), WithTargetScore(99))
	if !called {
		t.Error("provider func should have been called")
	}
}

func TestNSFWPenalty(t *testing.T) {
	s := New()
	clean := s.ScorePost(Post{Title: "What's your favorite programming book?"})
	nsfw := s.ScorePost(Post{Title: "What's your favorite programming book?", IsNSFW: true})
	if nsfw.Score >= clean.Score {
		t.Errorf("NSFW (%d) should score lower than clean (%d)", nsfw.Score, clean.Score)
	}
}

func TestImagePostSignal(t *testing.T) {
	s := New()
	result := s.ScorePost(Post{Title: "My new battlestation setup", PostType: PostImage})
	has := false
	for _, sig := range result.Signals {
		if sig.Name == "image_post" {
			has = true
			break
		}
	}
	if !has {
		t.Error("should detect image_post signal")
	}
}
