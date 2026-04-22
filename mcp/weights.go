package mcp

import (
	"context"

	"github.com/teslashibe/mcptool"
	redditviral "github.com/teslashibe/redditviral-go"
)

// WeightsInput is the typed input for redditviral_weights.
type WeightsInput struct{}

func weights(_ context.Context, s *redditviral.Scorer, _ WeightsInput) (any, error) {
	return s.Weights(), nil
}

var weightsTools = []mcptool.Tool{
	mcptool.Define[*redditviral.Scorer, WeightsInput](
		"redditviral_weights",
		"Return the scorer's current weight configuration (title, body, format, engagement, account, negative)",
		"Weights",
		weights,
	),
}
