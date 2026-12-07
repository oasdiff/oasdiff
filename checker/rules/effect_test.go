package rules_test

import (
	"testing"

	"github.com/oasdiff/oasdiff/checker/rules"
	"github.com/stretchr/testify/require"
)

// Under `not`, narrowing and widening swap and an effect with no direction
// stays as it is.
func TestEffectReversed(t *testing.T) {
	require.Equal(t, rules.EffectWidens, rules.EffectNarrows.Reversed())
	require.Equal(t, rules.EffectNarrows, rules.EffectWidens.Reversed())
	for _, effect := range []rules.Effect{rules.EffectNone, rules.EffectIncomparable, rules.EffectUnknown, rules.EffectViolation} {
		require.Equal(t, effect, effect.Reversed())
	}
}

// In a webhook the request and response sides swap, and a rule on neither
// side stays as it is.
func TestDirectionReversed(t *testing.T) {
	require.Equal(t, rules.DirectionResponse, rules.DirectionRequest.Reversed())
	require.Equal(t, rules.DirectionRequest, rules.DirectionResponse.Reversed())
	require.Equal(t, rules.DirectionNone, rules.DirectionNone.Reversed())
}
