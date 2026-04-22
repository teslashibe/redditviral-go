package mcp

import redditviral "github.com/teslashibe/redditviral-go"

// PostInput is the JSON-friendly mirror of [redditviral.Post]. Enum fields
// are surfaced as lowercase strings so agents pass "text" / "large" rather
// than internal integer constants.
type PostInput struct {
	Title         string `json:"title" jsonschema:"description=post title (required),required"`
	Body          string `json:"body,omitempty" jsonschema:"description=post body (text posts only)"`
	PostType      string `json:"post_type,omitempty" jsonschema:"description=content format; allowed: text,link,image,video,poll,crosspost; default text,enum=text,enum=link,enum=image,enum=video,enum=poll,enum=crosspost"`
	URL           string `json:"url,omitempty" jsonschema:"description=URL for link/image/video posts"`
	Subreddit     string `json:"subreddit,omitempty" jsonschema:"description=target subreddit name (without the r/ prefix)"`
	SubredditSize string `json:"subreddit_size,omitempty" jsonschema:"description=subscriber tier; allowed: micro,small,medium,large,mega; default micro,enum=micro,enum=small,enum=medium,enum=large,enum=mega"`
	Flair         string `json:"flair,omitempty" jsonschema:"description=post flair text"`
	IsNSFW        bool   `json:"is_nsfw,omitempty" jsonschema:"description=mark NSFW (severely limits distribution)"`
	IsSpoiler     bool   `json:"is_spoiler,omitempty" jsonschema:"description=mark as containing spoilers"`
}

// toPost converts the wire-format input into a [redditviral.Post].
func (in PostInput) toPost() redditviral.Post {
	return redditviral.Post{
		Title:         in.Title,
		Body:          in.Body,
		PostType:      parsePostType(in.PostType),
		URL:           in.URL,
		Subreddit:     in.Subreddit,
		SubredditSize: parseSubredditSize(in.SubredditSize),
		Flair:         in.Flair,
		IsNSFW:        in.IsNSFW,
		IsSpoiler:     in.IsSpoiler,
	}
}

// AuthorInput is the JSON-friendly mirror of [redditviral.AuthorProfile].
type AuthorInput struct {
	TotalKarma       int  `json:"total_karma,omitempty" jsonschema:"description=combined karma across link and comment posts"`
	LinkKarma        int  `json:"link_karma,omitempty" jsonschema:"description=karma from submitted posts"`
	CommentKarma     int  `json:"comment_karma,omitempty" jsonschema:"description=karma from comments"`
	AccountAgeDays   int  `json:"account_age_days,omitempty" jsonschema:"description=age of the author's Reddit account in days"`
	IsGold           bool `json:"is_gold,omitempty" jsonschema:"description=true if the author has Reddit Premium"`
	HasVerifiedEmail bool `json:"has_verified_email,omitempty" jsonschema:"description=true if the author's email is verified"`
}

func (in AuthorInput) toAuthor() redditviral.AuthorProfile {
	return redditviral.AuthorProfile{
		TotalKarma:       in.TotalKarma,
		LinkKarma:        in.LinkKarma,
		CommentKarma:     in.CommentKarma,
		AccountAgeDays:   in.AccountAgeDays,
		IsGold:           in.IsGold,
		HasVerifiedEmail: in.HasVerifiedEmail,
	}
}

// parsePostType maps the wire-format string to a [redditviral.PostType].
// Unknown / empty values fall back to PostText, matching the package's
// zero-value semantics.
func parsePostType(s string) redditviral.PostType {
	switch s {
	case "link":
		return redditviral.PostLink
	case "image":
		return redditviral.PostImage
	case "video":
		return redditviral.PostVideo
	case "poll":
		return redditviral.PostPoll
	case "crosspost":
		return redditviral.PostCrosspost
	default:
		return redditviral.PostText
	}
}

// parseSubredditSize maps the wire-format string to a
// [redditviral.SubredditSize]. Unknown / empty values fall back to
// SubredditMicro, matching the package's zero-value semantics.
func parseSubredditSize(s string) redditviral.SubredditSize {
	switch s {
	case "small":
		return redditviral.SubredditSmall
	case "medium":
		return redditviral.SubredditMedium
	case "large":
		return redditviral.SubredditLarge
	case "mega":
		return redditviral.SubredditMega
	default:
		return redditviral.SubredditMicro
	}
}
