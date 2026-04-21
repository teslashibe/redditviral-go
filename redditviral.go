package redditviral

// Scorer evaluates Reddit posts against the platform's ranking algorithms.
//
// Scorer is safe for concurrent use. Score, ScorePost, ScoreWithAuthor, and
// ScoreBatch are pure functions with no side effects.
type Scorer struct {
	weights    WeightSet
	provider   LLMProvider
	normalizer func(float64) int
}

// Option configures a Scorer.
type Option func(*Scorer)

// New creates a Scorer with default weights. No auth or network access
// required — scoring is pure local computation.
func New(opts ...Option) *Scorer {
	s := &Scorer{
		weights:    DefaultWeights(),
		normalizer: defaultNormalizer,
	}
	for _, o := range opts {
		o(s)
	}
	return s
}

// WithWeights overrides the default scoring weights.
func WithWeights(w WeightSet) Option {
	return func(s *Scorer) { s.weights = w }
}

// WithLLMProvider sets the LLM backend for Optimize/OptimizePost.
func WithLLMProvider(p LLMProvider) Option {
	return func(s *Scorer) { s.provider = p }
}

// WithScoreNormalizer overrides the default 0-100 normalization function.
func WithScoreNormalizer(fn func(float64) int) Option {
	return func(s *Scorer) {
		if fn != nil {
			s.normalizer = fn
		}
	}
}

// Weights returns a copy of the scorer's current weight configuration.
func (s *Scorer) Weights() WeightSet { return s.weights }

// Score evaluates a plain title and returns a viral score (0-100) with
// signals, feedback, and factor lists.
func (s *Scorer) Score(title string) ScoreResult {
	return scorePost(Post{Title: title}, nil, s.weights, s.normalizer)
}

// ScorePost evaluates a structured Post (with body, type, subreddit metadata).
func (s *Scorer) ScorePost(post Post) ScoreResult {
	return scorePost(post, nil, s.weights, s.normalizer)
}

// ScoreWithAuthor factors in author karma, account age, and verification.
func (s *Scorer) ScoreWithAuthor(post Post, author AuthorProfile) ScoreResult {
	return scorePost(post, &author, s.weights, s.normalizer)
}

// ScoreBatch scores multiple posts independently.
func (s *Scorer) ScoreBatch(posts []Post) []ScoreResult {
	results := make([]ScoreResult, len(posts))
	for i, p := range posts {
		results[i] = scorePost(p, nil, s.weights, s.normalizer)
	}
	return results
}
