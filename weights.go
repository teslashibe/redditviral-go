package redditviral

// WeightSet defines the multiplicative weights for each scoring dimension.
// Reddit's ranking is dominated by velocity and time decay, but content quality
// determines whether a post achieves the velocity it needs.
type WeightSet struct {
	TitleQuality     float64 `json:"titleQuality"`
	BodyQuality      float64 `json:"bodyQuality"`
	FormatMatch      float64 `json:"formatMatch"`
	EngagementInvite float64 `json:"engagementInvite"`
	AccountAuthority float64 `json:"accountAuthority"`
	NegativeSignals  float64 `json:"negativeSignals"`
}

// DefaultWeights returns weights calibrated to Reddit's ranking dynamics.
// Title quality is weighted highest because it determines click-through rate,
// which drives the upvote velocity that dominates the Hot formula.
func DefaultWeights() WeightSet {
	return WeightSet{
		TitleQuality:     3.0,
		BodyQuality:      1.5,
		FormatMatch:      1.0,
		EngagementInvite: 2.0,
		AccountAuthority: 0.5,
		NegativeSignals:  3.0,
	}
}

// RedditHotConstants holds the constants from Reddit's open-source Hot formula.
// From reddit-archive/reddit _sorts.pyx:
//
//	hot = sign * log10(max(abs(score), 1)) + (seconds - 1134028003) / 45000
var RedditHotConstants = struct {
	Epoch        float64 // Reddit epoch: Dec 8, 2005 in Unix seconds
	TimeDiv      float64 // 45000 seconds ≈ 12.5 hours per ranking point
	WilsonZ      float64 // z-score for 80% confidence interval (Best sort)
}{
	Epoch:   1134028003,
	TimeDiv: 45000,
	WilsonZ: 1.281551565545,
}

// VelocityThresholds define upvotes-per-hour needed for visibility by subreddit size.
// These are approximate empirical values from public research.
var VelocityThresholds = map[SubredditSize]struct {
	FirstHourMin int
	FrontPageMin int
}{
	SubredditMicro:  {FirstHourMin: 3, FrontPageMin: 15},
	SubredditSmall:  {FirstHourMin: 10, FrontPageMin: 50},
	SubredditMedium: {FirstHourMin: 30, FrontPageMin: 150},
	SubredditLarge:  {FirstHourMin: 80, FrontPageMin: 500},
	SubredditMega:   {FirstHourMin: 200, FrontPageMin: 2000},
}
