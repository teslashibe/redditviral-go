package redditviral

import (
	"math"
	"sort"
	"strings"
)

func scorePost(post Post, author *AuthorProfile, weights WeightSet, normalize func(float64) int) ScoreResult {
	if strings.TrimSpace(post.Title) == "" {
		return ScoreResult{Score: 0, NegativeFactors: []string{"Post title is empty"}}
	}

	ctx := newSignalContext(post)

	var detected []Signal
	var titleScore, bodyScore float64

	for _, def := range allSignals {
		if def.detect(post, ctx) {
			sig := Signal{
				Name:        def.name,
				Category:    def.category,
				Impact:      def.impact,
				Description: def.desc,
			}
			detected = append(detected, sig)

			switch def.category {
			case CategoryTitle:
				titleScore += def.impact * weights.TitleQuality
			case CategoryBody:
				bodyScore += def.impact * weights.BodyQuality
			case CategoryEngagement:
				titleScore += def.impact * weights.EngagementInvite * 0.5
				bodyScore += def.impact * weights.EngagementInvite * 0.5
			case CategoryFormat:
				bodyScore += def.impact * weights.FormatMatch
			case CategoryNegative:
				titleScore += def.impact * weights.NegativeSignals
			}
		}
	}

	if author != nil {
		authorSigs := applyAuthorSignals(*author)
		for _, sig := range authorSigs {
			detected = append(detected, sig)
			titleScore += sig.Impact * weights.AccountAuthority
		}
	}

	raw := titleScore + bodyScore
	score := normalize(raw)

	positive, negative := factorLists(detected)
	feedback := buildFeedback(post, ctx, detected, score)

	return ScoreResult{
		Score:           score,
		RawScore:        raw,
		TitleScore:      titleScore,
		BodyScore:       bodyScore,
		Signals:         detected,
		Feedback:        feedback,
		PositiveFactors: positive,
		NegativeFactors: negative,
	}
}

// defaultNormalizer maps the raw weighted score to 0-100 using a sigmoid.
// Calibrated so:
//
//	raw ~= -5  → score ~= 10  (spam/garbage)
//	raw ~= 10  → score ~= 40  (mediocre)
//	raw ~= 25  → score ~= 55  (decent)
//	raw ~= 45  → score ~= 75  (strong)
//	raw ~= 70  → score ~= 90  (excellent)
func defaultNormalizer(raw float64) int {
	const k = 0.06
	const mid = 30.0
	s := 100.0 / (1.0 + math.Exp(-k*(raw-mid)))
	if s < 0 {
		s = 0
	}
	if s > 100 {
		s = 100
	}
	return int(math.Round(s))
}

func factorLists(signals []Signal) (positive, negative []string) {
	type pair struct {
		desc   string
		impact float64
	}
	var pos, neg []pair

	for _, s := range signals {
		if s.Impact >= 0 {
			pos = append(pos, pair{s.Description, s.Impact})
		} else {
			neg = append(neg, pair{s.Description, -s.Impact})
		}
	}

	sort.SliceStable(pos, func(i, j int) bool { return pos[i].impact > pos[j].impact })
	sort.SliceStable(neg, func(i, j int) bool { return neg[i].impact > neg[j].impact })

	for _, p := range pos {
		positive = append(positive, p.desc)
	}
	for _, n := range neg {
		negative = append(negative, n.desc)
	}
	return positive, negative
}
