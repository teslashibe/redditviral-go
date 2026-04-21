package redditviral

import (
	"regexp"
	"strings"
	"unicode"
)

type signalContext struct {
	title        string
	titleLower   string
	titleLen     int
	titleWords   int
	body         string
	bodyLower    string
	bodyLen      int
	bodyWords    int
	paragraphs   int
	hasURL       bool
	upperRatio   float64
	bodyUpperR   float64
	hasTLDR      bool
	hasBullets   bool
	hasHeaders   bool
}

var (
	urlRegex    = regexp.MustCompile(`https?://[^\s]+`)
	numberRegex = regexp.MustCompile(`\b\d+(\.\d+)?[%xX]?\b`)
	listRegex   = regexp.MustCompile(`(?m)^\s*\d+[.)\]]\s+`)
	bulletRegex = regexp.MustCompile(`(?m)^\s*[-*•]\s+`)
	headerRegex = regexp.MustCompile(`(?m)^#{1,6}\s+`)
	bracketTag  = regexp.MustCompile(`\[.+?\]`)
	moneyRegex  = regexp.MustCompile(`\$[\d,]+`)
)

func newSignalContext(post Post) *signalContext {
	c := &signalContext{
		title:      post.Title,
		titleLower: strings.ToLower(post.Title),
		titleLen:   len([]rune(post.Title)),
		body:       post.Body,
		bodyLower:  strings.ToLower(post.Body),
		bodyLen:    len([]rune(post.Body)),
	}
	c.titleWords = len(strings.Fields(post.Title))
	c.bodyWords = len(strings.Fields(post.Body))
	c.hasURL = urlRegex.MatchString(post.Body) || urlRegex.MatchString(post.URL)
	c.upperRatio = upperRatio(post.Title)
	c.bodyUpperR = upperRatio(post.Body)

	for _, line := range strings.Split(post.Body, "\n") {
		if strings.TrimSpace(line) == "" {
			c.paragraphs++
		}
	}

	bl := c.bodyLower
	c.hasTLDR = strings.Contains(bl, "tl;dr") || strings.Contains(bl, "tldr") || strings.Contains(bl, "tl:dr")
	c.hasBullets = bulletRegex.MatchString(post.Body) || listRegex.MatchString(post.Body)
	c.hasHeaders = headerRegex.MatchString(post.Body)
	return c
}

type signalDef struct {
	name     string
	category SignalCategory
	desc     string
	impact   float64
	detect   func(Post, *signalContext) bool
}

var allSignals = []signalDef{
	// === Title signals (highest impact) ===
	{
		name: "question_title", category: CategoryTitle,
		desc: "Question titles invite comments and engagement — the primary driver of visibility",
		impact: 8.0,
		detect: func(p Post, c *signalContext) bool {
			t := strings.TrimSpace(c.title)
			if len(t) > 0 && t[len(t)-1] == '?' {
				return true
			}
			return containsAny(c.titleLower,
				"what is", "what are", "how do", "how to", "why do", "why is",
				"anyone else", "has anyone", "what's your", "what would",
				"am i the only", "does anyone", "is it just me")
		},
	},
	{
		name: "specific_numbers", category: CategoryTitle,
		desc: "Specific data points add credibility and curiosity",
		impact: 5.0,
		detect: func(p Post, c *signalContext) bool {
			return numberRegex.MatchString(c.title) || moneyRegex.MatchString(c.title)
		},
	},
	{
		name: "personal_experience", category: CategoryTitle,
		desc: "First-person stories (\"I just...\", \"My...\") drive engagement on Reddit",
		impact: 4.0,
		detect: func(p Post, c *signalContext) bool {
			return containsAny(c.titleLower,
				"i just", "i finally", "my first", "i made", "i built",
				"i learned", "i tried", "i discovered", "after years",
				"i spent", "today i", "just found out", "i realized")
		},
	},
	{
		name: "how_to_guide", category: CategoryTitle,
		desc: "How-to and guide posts consistently outperform on Reddit",
		impact: 3.0,
		detect: func(p Post, c *signalContext) bool {
			return containsAny(c.titleLower,
				"how to", "guide to", "step by step", "beginner's guide",
				"a guide", "tutorial", "walkthrough", "cheat sheet",
				"everything you need to know", "explained")
		},
	},
	{
		name: "emotional_hook", category: CategoryTitle,
		desc: "Surprise, controversy, or curiosity hooks increase click-through rate",
		impact: 4.0,
		detect: func(p Post, c *signalContext) bool {
			return containsAny(c.titleLower,
				"turns out", "apparently", "finally", "just realized",
				"nobody talks about", "underrated", "overrated",
				"unpopular opinion", "hot take", "am i wrong",
				"can we talk about", "why does nobody",
				"the real reason", "what nobody tells you")
		},
	},
	{
		name: "optimal_title_length", category: CategoryTitle,
		desc: "Title length 60-150 characters is the sweet spot for Reddit",
		impact: 2.0,
		detect: func(p Post, c *signalContext) bool {
			return c.titleLen >= 60 && c.titleLen <= 150
		},
	},
	{
		name: "bracket_tag", category: CategoryTitle,
		desc: "Tags like [OC], [Serious], [Discussion] signal intent and boost CTR",
		impact: 1.5,
		detect: func(p Post, c *signalContext) bool {
			return bracketTag.MatchString(c.title)
		},
	},
	{
		name: "title_too_short", category: CategoryNegative,
		desc: "Titles under 20 characters lack context and get skipped",
		impact: -3.0,
		detect: func(p Post, c *signalContext) bool {
			return c.titleLen > 0 && c.titleLen < 20
		},
	},
	{
		name: "title_too_long", category: CategoryNegative,
		desc: "Titles over 300 characters get truncated and feel spammy",
		impact: -2.0,
		detect: func(p Post, c *signalContext) bool {
			return c.titleLen > 300
		},
	},
	{
		name: "clickbait_title", category: CategoryNegative,
		desc: "Clickbait phrasing triggers downvotes on Reddit — communities punish it",
		impact: -5.0,
		detect: func(p Post, c *signalContext) bool {
			return containsAny(c.titleLower,
				"you won't believe", "shocking", "this will blow your mind",
				"number 5 will", "doctors hate", "one weird trick",
				"the truth about", "jaw dropping")
		},
	},
	{
		name: "all_caps_title", category: CategoryNegative,
		desc: "ALL CAPS titles get downvoted aggressively on most subreddits",
		impact: -4.0,
		detect: func(p Post, c *signalContext) bool {
			return c.upperRatio > 0.30 && c.titleLen > 10
		},
	},

	// === Body signals ===
	{
		name: "tldr_present", category: CategoryBody,
		desc: "TL;DR section helps long posts — Redditors appreciate the summary",
		impact: 2.0,
		detect: func(p Post, c *signalContext) bool {
			return c.bodyLen > 500 && c.hasTLDR
		},
	},
	{
		name: "formatted_body", category: CategoryBody,
		desc: "Well-formatted posts (bullets, headers, paragraphs) get more upvotes",
		impact: 2.5,
		detect: func(p Post, c *signalContext) bool {
			return c.bodyLen > 200 && (c.hasBullets || c.hasHeaders) && c.paragraphs >= 2
		},
	},
	{
		name: "optimal_body_length", category: CategoryBody,
		desc: "Text posts between 500-2000 characters hit the engagement sweet spot",
		impact: 2.0,
		detect: func(p Post, c *signalContext) bool {
			return p.PostType == PostText && c.bodyLen >= 500 && c.bodyLen <= 2000
		},
	},
	{
		name: "story_arc", category: CategoryBody,
		desc: "Narrative structure (setup → conflict → resolution) drives engagement",
		impact: 3.0,
		detect: func(p Post, c *signalContext) bool {
			return containsAny(c.bodyLower,
				"and then", "turns out", "long story short",
				"the result", "in the end", "lesson learned",
				"what happened next", "plot twist", "to my surprise")
		},
	},
	{
		name: "value_first", category: CategoryBody,
		desc: "Key information in the first paragraph drives early upvotes",
		impact: 2.0,
		detect: func(p Post, c *signalContext) bool {
			if c.bodyLen < 200 {
				return false
			}
			first := c.bodyLower
			if idx := strings.Index(first, "\n\n"); idx > 0 && idx < 500 {
				first = first[:idx]
			} else if len(first) > 300 {
				first = first[:300]
			}
			return containsAny(first,
				"here's", "here is", "the answer", "the key", "the short version",
				"basically", "in short", "the main thing")
		},
	},
	{
		name: "source_links", category: CategoryBody,
		desc: "Citations and source links add credibility",
		impact: 1.5,
		detect: func(p Post, c *signalContext) bool {
			return c.bodyLen > 200 && urlRegex.MatchString(c.body) &&
				containsAny(c.bodyLower, "source", "according to", "study", "research", "data")
		},
	},
	{
		name: "wall_of_text", category: CategoryNegative,
		desc: "Long unformatted text walls get skipped — add line breaks and structure",
		impact: -3.0,
		detect: func(p Post, c *signalContext) bool {
			return c.bodyLen > 2000 && c.paragraphs < 2 && !c.hasBullets && !c.hasHeaders
		},
	},
	{
		name: "too_short_body", category: CategoryNegative,
		desc: "Text post with very short body provides no value and gets downvoted",
		impact: -2.0,
		detect: func(p Post, c *signalContext) bool {
			return p.PostType == PostText && c.bodyLen > 0 && c.bodyLen < 50
		},
	},

	// === Engagement triggers ===
	{
		name: "asks_for_input", category: CategoryEngagement,
		desc: "Directly asking for opinions/experiences drives comment velocity",
		impact: 4.0,
		detect: func(p Post, c *signalContext) bool {
			combined := c.titleLower + " " + c.bodyLower
			return containsAny(combined,
				"what do you think", "what's your experience", "any tips",
				"any advice", "thoughts?", "recommendations?",
				"what would you do", "what's your take", "help me decide",
				"what am i missing", "what are your favorites")
		},
	},
	{
		name: "discussion_starter", category: CategoryEngagement,
		desc: "Framing as a discussion invites back-and-forth",
		impact: 2.5,
		detect: func(p Post, c *signalContext) bool {
			return containsAny(c.titleLower, "[discussion]", "let's discuss",
				"debate:", "cmv:", "change my view", "ama", "ask me anything")
		},
	},

	// === Format signals ===
	{
		name: "image_post", category: CategoryFormat,
		desc: "Image posts get higher CTR in visual subreddits",
		impact: 2.0,
		detect: func(p Post, c *signalContext) bool {
			return p.PostType == PostImage
		},
	},
	{
		name: "video_post", category: CategoryFormat,
		desc: "Native Reddit video gets moderate engagement boost",
		impact: 1.0,
		detect: func(p Post, c *signalContext) bool {
			return p.PostType == PostVideo
		},
	},
	{
		name: "nsfw_penalty", category: CategoryNegative,
		desc: "NSFW posts are filtered from r/all and most feeds, severely limiting reach",
		impact: -5.0,
		detect: func(p Post, c *signalContext) bool {
			return p.IsNSFW
		},
	},

	// === Negative / self-promotion ===
	{
		name: "self_promotion", category: CategoryNegative,
		desc: "Self-promotional language triggers downvotes and mod removal on Reddit",
		impact: -8.0,
		detect: func(p Post, c *signalContext) bool {
			combined := c.titleLower + " " + c.bodyLower
			return containsAny(combined,
				"check out my", "my new product", "i just launched",
				"use code", "discount", "subscribe to my",
				"my youtube channel", "my website", "link in bio",
				"follow me on", "buy now", "limited time offer",
				"upvote this")
		},
	},
	{
		name: "spam_patterns", category: CategoryNegative,
		desc: "Spam/vote manipulation patterns trigger automod and bans",
		impact: -10.0,
		detect: func(p Post, c *signalContext) bool {
			combined := c.titleLower + " " + c.bodyLower
			return containsAny(combined,
				"upvote if you agree", "like and subscribe",
				"karma farming", "upvote for upvote",
				"free money", "dm me for")
		},
	},
}

// applyAuthorSignals adjusts the score based on account characteristics.
func applyAuthorSignals(author AuthorProfile) []Signal {
	var signals []Signal

	if author.TotalKarma > 10000 {
		signals = append(signals, Signal{
			Name: "high_karma", Category: CategoryAccount,
			Impact: 2.0, Description: "High-karma accounts get more initial trust from communities",
		})
	} else if author.TotalKarma < 100 {
		signals = append(signals, Signal{
			Name: "low_karma", Category: CategoryAccount,
			Impact: -2.0, Description: "Low-karma accounts face posting restrictions in many subreddits",
		})
	}

	if author.AccountAgeDays > 0 && author.AccountAgeDays < 30 {
		signals = append(signals, Signal{
			Name: "new_account", Category: CategoryAccount,
			Impact: -4.0, Description: "Accounts under 30 days old are filtered by AutoModerator in most subreddits",
		})
	}

	if author.HasVerifiedEmail {
		signals = append(signals, Signal{
			Name: "verified_email", Category: CategoryAccount,
			Impact: 1.0, Description: "Verified email reduces spam flags",
		})
	}

	return signals
}

func containsAny(s string, needles ...string) bool {
	for _, n := range needles {
		if strings.Contains(s, n) {
			return true
		}
	}
	return false
}

func upperRatio(s string) float64 {
	letters := 0
	upper := 0
	for _, r := range s {
		if unicode.IsLetter(r) {
			letters++
			if unicode.IsUpper(r) {
				upper++
			}
		}
	}
	if letters == 0 {
		return 0
	}
	return float64(upper) / float64(letters)
}
