package redditviral

import "errors"

// Sentinel errors.
var (
	ErrEmptyTitle      = errors.New("redditviral: post title is empty")
	ErrNoLLMProvider   = errors.New("redditviral: LLMProvider required for Optimize — use WithLLMProvider()")
	ErrLLMFailed       = errors.New("redditviral: LLM completion failed")
	ErrLLMParseFailed  = errors.New("redditviral: failed to parse LLM response as JSON")
	ErrMaxIterations   = errors.New("redditviral: reached max iterations without hitting target score")
	ErrContextCanceled = errors.New("redditviral: context canceled during optimization")
)
