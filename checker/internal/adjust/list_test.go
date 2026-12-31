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

// When additionalProperties is false and a patternProperties pattern cannot be
// compiled, the level stays at its ordinary value and a comment explains why,
// provided additionalProperties: false would have changed the level.
func TestList_AdditionalPropertiesFalseUncompilablePattern(t *testing.T) {
	list := adjust.List{adjust.AdditionalPropertiesFalse{UncompilablePattern: true}}

	level, comments := list.Apply(rules.Rule{Direction: rules.DirectionRequest, Effect: rules.EffectUnknown})
	require.Equal(t, rules.WARN, level)
	require.Equal(t, []string{adjust.RequestAdditionalPropertiesFalseUncompilablePatternCommentId}, comments)

	level, comments = list.Apply(rules.Rule{Direction: rules.DirectionResponse, Effect: rules.EffectNone})
	require.Equal(t, rules.INFO, level)
	require.Equal(t, []string{adjust.ResponseAdditionalPropertiesFalseUncompilablePatternCommentId}, comments)

	level, comments = list.Apply(rules.Rule{Direction: rules.DirectionResponse, Effect: rules.EffectNarrows})
	require.Equal(t, rules.INFO, level)
	require.Equal(t, []string{adjust.ResponseAdditionalPropertiesFalseUncompilablePatternCommentId}, comments)

	// When additionalProperties: false would not change the level, no comment is attached.
	level, comments = list.Apply(rules.Rule{Direction: rules.DirectionRequest, Effect: rules.EffectUnknown, Guards: []rules.Guard{rules.GuardSanctioned}})
	require.Equal(t, rules.INFO, level)
	require.Empty(t, comments)

	level, comments = list.Apply(rules.Rule{Direction: rules.DirectionRequest, Effect: rules.EffectViolation})
	require.Equal(t, rules.ERR, level)
	require.Empty(t, comments)

	level, comments = list.Apply(rules.Rule{Direction: rules.DirectionResponse, Effect: rules.EffectNone, Guards: []rules.Guard{rules.GuardWriteOnly}})
	require.Equal(t, rules.INFO, level)
	require.Empty(t, comments)

	// Under `not`, the ordinary effect is reversed while keeping the note.
	withNot := adjust.List{}.With(adjust.AdditionalPropertiesFalse{UncompilablePattern: true}).With(adjust.Negation{})
	level, comments = withNot.Apply(rules.Rule{Direction: rules.DirectionRequest, Effect: rules.EffectUnknown})
	require.Equal(t, rules.WARN, level)
	require.Equal(t, []string{adjust.RequestAdditionalPropertiesFalseUncompilablePatternCommentId}, comments)

	level, comments = withNot.Apply(rules.Rule{Direction: rules.DirectionResponse, Effect: rules.EffectNarrows})
	require.Equal(t, rules.ERR, level)
	require.Equal(t, []string{adjust.ResponseAdditionalPropertiesFalseUncompilablePatternCommentId, adjust.NegatedCommentId}, comments)
}
