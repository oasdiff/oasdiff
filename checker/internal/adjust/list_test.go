package adjust_test

import (
	"testing"

	"github.com/oasdiff/oasdiff/checker/internal/adjust"
	"github.com/oasdiff/oasdiff/checker/rules"
	"github.com/stretchr/testify/require"
)

// The list is in the order the adjustments are applied in, whatever order
// they were added in, and holds each one once.
func TestList_With(t *testing.T) {
	list := adjust.List{}.
		With(adjust.Guard(rules.GuardReadOnly)).
		With(adjust.Negation{}).
		With(adjust.Webhook{}).
		With(adjust.Guard(rules.GuardWriteOnly)).
		With(adjust.Negation{})

	require.Equal(t, adjust.List{
		adjust.Webhook{},
		adjust.Negation{},
		adjust.Guard(rules.GuardReadOnly),
		adjust.Guard(rules.GuardWriteOnly),
	}, list)
}

// Adding to a list leaves the list it was added to as it was.
func TestList_WithLeavesReceiver(t *testing.T) {
	list := adjust.List{}.With(adjust.Negation{})
	_ = list.With(adjust.Webhook{})

	require.Equal(t, adjust.List{adjust.Negation{}}, list)
}

func TestList_Without(t *testing.T) {
	list := adjust.List{}.With(adjust.Guard(rules.GuardReadOnly)).With(adjust.Negation{})

	require.Equal(t, adjust.List{adjust.Negation{}}, list.Without(adjust.Guard(rules.GuardReadOnly)))
	require.Nil(t, list.Without(adjust.Guard(rules.GuardReadOnly)).Without(adjust.Negation{}))
}

// The effect and the comment follow the side of the wire the rule is on.
func TestList_AdditionalPropertiesFalse(t *testing.T) {
	list := adjust.List{adjust.AdditionalPropertiesFalse{}}

	level, comments := list.Apply(rules.Rule{Direction: rules.DirectionRequest, Effect: rules.EffectUnknown})
	require.Equal(t, rules.ERR, level)
	require.Equal(t, []string{adjust.RequestAdditionalPropertiesFalseCommentId}, comments)

	level, comments = list.Apply(rules.Rule{Direction: rules.DirectionResponse, Effect: rules.EffectNone})
	require.Equal(t, rules.ERR, level)
	require.Equal(t, []string{adjust.ResponseAdditionalPropertiesFalseCommentId}, comments)
}

// A change under `not` has the effect of additionalProperties: false
// reversed, whichever of the two was found first.
func TestList_AdditionalPropertiesFalseUnderNot(t *testing.T) {
	removal := rules.Rule{Direction: rules.DirectionRequest, Kind: rules.KindExistence, Effect: rules.EffectUnknown}
	comments := []string{adjust.RequestAdditionalPropertiesFalseCommentId, adjust.NegatedCommentId}

	for _, list := range []adjust.List{
		adjust.List{}.With(adjust.AdditionalPropertiesFalse{}).With(adjust.Negation{}),
		adjust.List{}.With(adjust.Negation{}).With(adjust.AdditionalPropertiesFalse{}),
	} {
		level, got := list.Apply(removal)
		require.Equal(t, rules.INFO, level)
		require.Equal(t, comments, got)
	}
}

func TestList_UnevaluatedPropertiesFalse(t *testing.T) {
	list := adjust.List{adjust.UnevaluatedPropertiesFalse{}}

	level, comments := list.Apply(rules.Rule{Direction: rules.DirectionRequest, Effect: rules.EffectUnknown})
	require.Equal(t, rules.ERR, level)
	require.Equal(t, []string{adjust.RequestUnevaluatedPropertiesFalseCommentId}, comments)

	level, comments = list.Apply(rules.Rule{Direction: rules.DirectionResponse, Effect: rules.EffectNone})
	require.Equal(t, rules.ERR, level)
	require.Equal(t, []string{adjust.ResponseUnevaluatedPropertiesFalseCommentId}, comments)
}

func TestList_UnevaluatedPropertiesFalseUnderNot(t *testing.T) {
	removal := rules.Rule{Direction: rules.DirectionRequest, Kind: rules.KindExistence, Effect: rules.EffectUnknown}
	comments := []string{adjust.RequestUnevaluatedPropertiesFalseCommentId, adjust.NegatedCommentId}

	for _, list := range []adjust.List{
		adjust.List{}.With(adjust.UnevaluatedPropertiesFalse{}).With(adjust.Negation{}),
		adjust.List{}.With(adjust.Negation{}).With(adjust.UnevaluatedPropertiesFalse{}),
	} {
		level, got := list.Apply(removal)
		require.Equal(t, rules.INFO, level)
		require.Equal(t, comments, got)
	}
}
