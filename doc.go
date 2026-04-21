// Package redditviral scores Reddit posts for viral potential using the
// platform's open-source ranking algorithms (Hot, Best, Controversial).
//
// Reddit's Hot formula: sign × log₁₀(max(|score|, 1)) + seconds / 45000
//
// Since ranking is dominated by upvote velocity and time decay, this package
// analyses the content signals that drive click-through rate and engagement:
// title quality, body formatting, engagement hooks, and subreddit fit.
//
// Quick start:
//
//	scorer := redditviral.New()
//	result := scorer.Score("What's the most underrated Go library you use daily?")
//	fmt.Println(result.Score)    // 0-100 viral score
//	fmt.Println(result.Feedback) // actionable suggestions
//
// Structured scoring:
//
//	post := redditviral.Post{
//	    Title:    "I spent 6 months rewriting our backend in Go. Here's what I learned.",
//	    Body:     "After years of Python...",
//	    PostType: redditviral.PostText,
//	}
//	result := scorer.ScorePost(post)
//
// LLM-assisted optimization:
//
//	scorer := redditviral.New(redditviral.WithLLMProvider(myProvider))
//	opt, _ := scorer.Optimize(ctx, "My draft title",
//	    redditviral.WithSubreddit("golang"),
//	    redditviral.WithMaxIterations(3),
//	)
//	fmt.Println(opt.Best.Title)
package redditviral
