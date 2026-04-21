package redditviral

// PostType is the content format of a Reddit submission.
type PostType int

const (
	PostText PostType = iota
	PostLink
	PostImage
	PostVideo
	PostPoll
	PostCrosspost
)

// String returns the lowercase name of the post type.
func (p PostType) String() string {
	switch p {
	case PostLink:
		return "link"
	case PostImage:
		return "image"
	case PostVideo:
		return "video"
	case PostPoll:
		return "poll"
	case PostCrosspost:
		return "crosspost"
	default:
		return "text"
	}
}

// SubredditSize categorises subreddit subscriber count tiers.
// Affects scoring because time-decay velocity requirements differ by tier.
type SubredditSize int

const (
	SubredditMicro  SubredditSize = iota // <50K subscribers
	SubredditSmall                       // 50K-200K
	SubredditMedium                      // 200K-500K
	SubredditLarge                       // 500K-2M
	SubredditMega                        // 2M+
)

// String returns a human-readable label.
func (s SubredditSize) String() string {
	switch s {
	case SubredditSmall:
		return "small"
	case SubredditMedium:
		return "medium"
	case SubredditLarge:
		return "large"
	case SubredditMega:
		return "mega"
	default:
		return "micro"
	}
}

// Post is the input to the scorer.
type Post struct {
	Title         string        `json:"title"`
	Body          string        `json:"body,omitempty"`
	PostType      PostType      `json:"postType,omitempty"`
	URL           string        `json:"url,omitempty"`
	Subreddit     string        `json:"subreddit,omitempty"`
	SubredditSize SubredditSize `json:"subredditSize,omitempty"`
	Flair         string        `json:"flair,omitempty"`
	IsNSFW        bool          `json:"isNSFW,omitempty"`
	IsSpoiler     bool          `json:"isSpoiler,omitempty"`
}

// AuthorProfile provides optional author context.
type AuthorProfile struct {
	TotalKarma       int  `json:"totalKarma"`
	LinkKarma        int  `json:"linkKarma"`
	CommentKarma     int  `json:"commentKarma"`
	AccountAgeDays   int  `json:"accountAgeDays"`
	IsGold           bool `json:"isGold"`
	HasVerifiedEmail bool `json:"hasVerifiedEmail"`
}

// ScoreResult is the output of scoring a single post.
type ScoreResult struct {
	Score           int          `json:"score"`
	RawScore        float64      `json:"rawScore"`
	TitleScore      float64      `json:"titleScore"`
	BodyScore       float64      `json:"bodyScore"`
	Signals         []Signal     `json:"signals"`
	Feedback        []Suggestion `json:"feedback"`
	PositiveFactors []string     `json:"positiveFactors"`
	NegativeFactors []string     `json:"negativeFactors"`
}

// SignalCategory groups signals by what they affect.
type SignalCategory string

const (
	CategoryTitle      SignalCategory = "title"
	CategoryBody       SignalCategory = "body"
	CategoryFormat     SignalCategory = "format"
	CategoryAccount    SignalCategory = "account"
	CategoryNegative   SignalCategory = "negative"
	CategoryEngagement SignalCategory = "engagement"
)

// Signal is a detected content signal that affects scoring.
type Signal struct {
	Name        string         `json:"name"`
	Category    SignalCategory `json:"category"`
	Impact      float64        `json:"impact"`
	Description string         `json:"description"`
}

// Suggestion is a specific, actionable improvement recommendation.
type Suggestion struct {
	Priority    int    `json:"priority"`
	Category    string `json:"category"`
	Action      string `json:"action"`
	Description string `json:"description"`
	Impact      string `json:"impact"`
}

// OptimizeResult is the output of LLM-assisted optimization.
type OptimizeResult struct {
	Original   ScoreResult `json:"original"`
	Iterations []Iteration `json:"iterations"`
	Best       Iteration   `json:"best"`
}

// Iteration represents one LLM rewrite attempt.
type Iteration struct {
	Number    int         `json:"number"`
	Title     string      `json:"title"`
	Body      string      `json:"body"`
	Score     ScoreResult `json:"score"`
	Reasoning string      `json:"reasoning"`
}
