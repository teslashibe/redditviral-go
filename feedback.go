package redditviral

import "sort"

func buildFeedback(post Post, ctx *signalContext, signals []Signal, score int) []Suggestion {
	detected := make(map[string]Signal, len(signals))
	for _, s := range signals {
		detected[s.Name] = s
	}

	var suggestions []Suggestion
	for _, rule := range feedbackRules {
		if s := rule(post, ctx, detected, score); s != nil {
			suggestions = append(suggestions, *s)
		}
	}
	sort.SliceStable(suggestions, func(i, j int) bool {
		return suggestions[i].Priority < suggestions[j].Priority
	})
	return suggestions
}

type feedbackRule func(Post, *signalContext, map[string]Signal, int) *Suggestion

var feedbackRules = []feedbackRule{
	// === Fix critical negatives ===
	negFix("spam_patterns", 1, "remove", "high",
		"Remove engagement-bait phrases. Reddit communities and AutoModerator will remove or shadowban these posts."),

	negFix("self_promotion", 1, "rewrite", "high",
		"Reframe promotional language as value-first content. Reddit's 10:1 rule requires 10 genuine contributions per 1 promotional post."),

	negFix("clickbait_title", 2, "rewrite", "high",
		"Replace clickbait with a specific, honest title. Reddit communities actively downvote clickbait — it's the opposite of X/Twitter."),

	negFix("all_caps_title", 2, "rewrite", "high",
		"Remove ALL CAPS. It reads as shouting and gets downvoted on nearly every subreddit."),

	negFix("nsfw_penalty", 3, "remove", "high",
		"NSFW flag severely limits distribution — post is hidden from r/all and filtered in most feeds. Remove if not actually NSFW."),

	negFix("wall_of_text", 3, "restructure", "medium",
		"Break up the text wall with paragraph breaks, bullet points, or headers. Long unformatted text gets skipped."),

	negFix("too_short_body", 3, "expand", "medium",
		"Add more substance to the body. Text posts with under 50 characters provide no value and get downvoted."),

	negFix("title_too_short", 3, "rewrite", "medium",
		"Expand the title to 60-150 characters. Short titles lack context and get scrolled past."),

	// === Add missing high-impact signals ===
	missing("question_title", 4, "rewrite", "high",
		"Reframe as a question or add a question. Question titles drive comments, which boost velocity — Reddit's most important ranking signal."),

	missing("personal_experience", 5, "rewrite", "high",
		"Add a personal angle (\"I just...\", \"After 3 years of...\"). Reddit rewards authenticity and first-person stories."),

	missing("specific_numbers", 6, "add", "medium",
		"Include a specific number or data point. \"5 things I learned\" outperforms \"Things I learned\" consistently."),

	missing("asks_for_input", 7, "add", "medium",
		"End the post with a question to the community. Comment velocity in the first hour is critical for Reddit's Hot ranking."),

	missing("emotional_hook", 8, "rewrite", "medium",
		"Add a curiosity or surprise element. \"Turns out...\", \"I finally...\", or \"Nobody talks about...\" boost click-through."),

	// === Format improvements ===
	func(p Post, ctx *signalContext, detected map[string]Signal, score int) *Suggestion {
		if p.PostType == PostText && ctx.bodyLen > 800 && !ctx.hasTLDR {
			return &Suggestion{
				Priority: 9, Category: "body", Action: "add", Impact: "low",
				Description: "Add a TL;DR section. Long text posts get more engagement when they include a summary.",
			}
		}
		return nil
	},

	missing("formatted_body", 10, "restructure", "low",
		"Add formatting (bullet points, headers, line breaks) to improve readability."),

	func(p Post, ctx *signalContext, detected map[string]Signal, score int) *Suggestion {
		if _, ok := detected["optimal_title_length"]; !ok && ctx.titleLen > 0 {
			if ctx.titleLen < 60 {
				return &Suggestion{
					Priority: 10, Category: "title", Action: "expand", Impact: "low",
					Description: "Expand the title to at least 60 characters for more context and click-through.",
				}
			}
		}
		return nil
	},
}

func negFix(name string, priority int, action, impact, desc string) feedbackRule {
	return func(p Post, ctx *signalContext, detected map[string]Signal, score int) *Suggestion {
		if _, ok := detected[name]; !ok {
			return nil
		}
		return &Suggestion{Priority: priority, Category: "negative", Action: action, Description: desc, Impact: impact}
	}
}

func missing(name string, priority int, action, impact, desc string) feedbackRule {
	return func(p Post, ctx *signalContext, detected map[string]Signal, score int) *Suggestion {
		if _, ok := detected[name]; ok {
			return nil
		}
		return &Suggestion{Priority: priority, Category: "engagement", Action: action, Description: desc, Impact: impact}
	}
}
