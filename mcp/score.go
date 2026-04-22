package mcp

import (
	"context"

	"github.com/teslashibe/mcptool"
	redditviral "github.com/teslashibe/redditviral-go"
)

// ScoreInput is the typed input for redditviral_score.
type ScoreInput struct {
	Title string `json:"title" jsonschema:"description=draft post title to score (required),required"`
}

func score(_ context.Context, s *redditviral.Scorer, in ScoreInput) (any, error) {
	return s.Score(in.Title), nil
}

// ScorePostInput is the typed input for redditviral_score_post. It mirrors
// [PostInput] one-to-one so agents can score a fully structured post.
type ScorePostInput struct {
	PostInput
}

func scorePost(_ context.Context, s *redditviral.Scorer, in ScorePostInput) (any, error) {
	return s.ScorePost(in.toPost()), nil
}

// ScoreWithAuthorInput is the typed input for redditviral_score_with_author.
type ScoreWithAuthorInput struct {
	Post   PostInput   `json:"post" jsonschema:"description=structured post being scored (required),required"`
	Author AuthorInput `json:"author" jsonschema:"description=author profile context (karma, age, verification),required"`
}

func scoreWithAuthor(_ context.Context, s *redditviral.Scorer, in ScoreWithAuthorInput) (any, error) {
	return s.ScoreWithAuthor(in.Post.toPost(), in.Author.toAuthor()), nil
}

// ScoreBatchInput is the typed input for redditviral_score_batch.
type ScoreBatchInput struct {
	Posts []PostInput `json:"posts" jsonschema:"description=batch of posts to score independently (required),required"`
}

func scoreBatch(_ context.Context, s *redditviral.Scorer, in ScoreBatchInput) (any, error) {
	posts := make([]redditviral.Post, len(in.Posts))
	for i, p := range in.Posts {
		posts[i] = p.toPost()
	}
	results := s.ScoreBatch(posts)
	return mcptool.PageOf(results, "", 0), nil
}

var scoreTools = []mcptool.Tool{
	mcptool.Define[*redditviral.Scorer, ScoreInput](
		"redditviral_score",
		"Score a Reddit post title (0-100) with signals, feedback, and positive/negative factor lists",
		"Score",
		score,
	),
	mcptool.Define[*redditviral.Scorer, ScorePostInput](
		"redditviral_score_post",
		"Score a structured Reddit post (title, body, type, subreddit metadata) for viral potential",
		"ScorePost",
		scorePost,
	),
	mcptool.Define[*redditviral.Scorer, ScoreWithAuthorInput](
		"redditviral_score_with_author",
		"Score a Reddit post and factor in author karma, account age, and verification",
		"ScoreWithAuthor",
		scoreWithAuthor,
	),
	mcptool.Define[*redditviral.Scorer, ScoreBatchInput](
		"redditviral_score_batch",
		"Score multiple Reddit posts independently in a single call",
		"ScoreBatch",
		scoreBatch,
	),
}
