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

// The side of the wire is part of the adjustment, so the two are different
// entries.
func TestList_AdditionalPropertiesFalse(t *testing.T) {
	request := adjust.AdditionalPropertiesFalse(rules.DirectionRequest)
	response := adjust.AdditionalPropertiesFalse(rules.DirectionResponse)

	level, comments := adjust.List{request}.Apply(rules.Rule{Direction: rules.DirectionRequest, Effect: rules.EffectUnknown})
	require.Equal(t, rules.ERR, level)
	require.Equal(t, []string{adjust.RequestAdditionalPropertiesFalseCommentId}, comments)

	level, comments = adjust.List{response}.Apply(rules.Rule{Direction: rules.DirectionResponse, Effect: rules.EffectNone})
	require.Equal(t, rules.ERR, level)
	require.Equal(t, []string{adjust.ResponseAdditionalPropertiesFalseCommentId}, comments)
}
