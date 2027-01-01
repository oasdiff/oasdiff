package adjust_test

import (
	"testing"

	"github.com/oasdiff/oasdiff/checker/internal/adjust"
	"github.com/oasdiff/oasdiff/checker/rules"
	"github.com/stretchr/testify/require"
)

// In a webhook the consumer reads the request, so removing a required element
// of it widens what the consumer receives, and removing an optional one has
// no effect. A removal under `not` has the reverse effect.
func TestWebhook_RequestRemoval(t *testing.T) {
	removal := rules.Rule{Direction: rules.DirectionRequest, Kind: rules.KindExistence, Effect: rules.EffectUnknown, Level: rules.WARN}
	required, optional := adjust.Removal{Required: true}, adjust.Removal{}

	level, comments := adjust.List{}.With(adjust.Webhook{}).With(required).Apply(removal)
	require.Equal(t, rules.ERR, level)
	require.Equal(t, []string{adjust.RemovedRequiredCommentId}, comments)

	level, comments = adjust.List{}.With(adjust.Webhook{}).With(optional).Apply(removal)
	require.Equal(t, rules.INFO, level)
	require.Equal(t, []string{adjust.RemovedOptionalCommentId}, comments)

	// the order the facts were found in does not matter
	level, _ = adjust.List{}.With(adjust.Negation{}).With(required).With(adjust.Webhook{}).Apply(removal)
	require.Equal(t, rules.INFO, level)

	// on an endpoint the effect stays unknown, required or not
	for _, r := range []adjust.Removal{required, optional} {
		level, comments = adjust.List{}.With(r).Apply(removal)
		require.Equal(t, rules.WARN, level)
		require.Empty(t, comments)
	}
}

// In a webhook the API sends the request, so an object with
// additionalProperties: false rejects nothing that was removed from it: the
// removal is judged as a removal. The same holds for a property added to a
// webhook response, which the API receives.
func TestWebhook_AdditionalPropertiesFalse(t *testing.T) {
	removal := rules.Rule{Direction: rules.DirectionRequest, Kind: rules.KindExistence, Effect: rules.EffectUnknown, Level: rules.WARN}

	level, comments := adjust.List{}.With(adjust.Webhook{}).With(adjust.AdditionalPropertiesFalse{}).With(adjust.Removal{Required: true}).Apply(removal)
	require.Equal(t, rules.ERR, level)
	require.Equal(t, []string{adjust.RemovedRequiredCommentId}, comments)

	level, comments = adjust.List{}.With(adjust.Webhook{}).With(adjust.AdditionalPropertiesFalse{}).With(adjust.Removal{}).Apply(removal)
	require.Equal(t, rules.INFO, level)
	require.Equal(t, []string{adjust.RemovedOptionalCommentId}, comments)

	added := rules.Rule{Direction: rules.DirectionResponse, Kind: rules.KindExistence, Effect: rules.EffectNone, Level: rules.INFO}
	level, comments = adjust.List{}.With(adjust.Webhook{}).With(adjust.AdditionalPropertiesFalse{}).Apply(added)
	require.Equal(t, rules.INFO, level)
	require.Empty(t, comments)
}

func TestWebhook_UnevaluatedPropertiesFalse(t *testing.T) {
	removal := rules.Rule{Direction: rules.DirectionRequest, Kind: rules.KindExistence, Effect: rules.EffectUnknown, Level: rules.WARN}

	level, comments := adjust.List{}.With(adjust.Webhook{}).With(adjust.UnevaluatedPropertiesFalse{}).With(adjust.Removal{Required: true}).Apply(removal)
	require.Equal(t, rules.ERR, level)
	require.Equal(t, []string{adjust.RemovedRequiredCommentId}, comments)

	level, comments = adjust.List{}.With(adjust.Webhook{}).With(adjust.UnevaluatedPropertiesFalse{}).With(adjust.Removal{}).Apply(removal)
	require.Equal(t, rules.INFO, level)
	require.Equal(t, []string{adjust.RemovedOptionalCommentId}, comments)

	added := rules.Rule{Direction: rules.DirectionResponse, Kind: rules.KindExistence, Effect: rules.EffectNone, Level: rules.INFO}
	level, comments = adjust.List{}.With(adjust.Webhook{}).With(adjust.UnevaluatedPropertiesFalse{}).Apply(added)
	require.Equal(t, rules.INFO, level)
	require.Empty(t, comments)
}

// Only a removal has its unknown effect settled: anything else stays a
// warning on either side.
func TestWebhook_UnknownEffectOtherThanRemoval(t *testing.T) {
	rule := rules.Rule{Direction: rules.DirectionRequest, Kind: rules.KindConstraints, Effect: rules.EffectUnknown, Level: rules.WARN}

	level, comments := adjust.List{}.With(adjust.Webhook{}).With(adjust.Removal{Required: true}).Apply(rule)
	require.Equal(t, rules.WARN, level)
	require.Empty(t, comments)
}

// A rule on neither side of the wire, such as the removal of a webhook, is
// judged the same in a webhook.
func TestWebhook_KeepsUnsidedRules(t *testing.T) {
	unsided := rules.Rule{Direction: rules.DirectionNone, Kind: rules.KindExistence, Effect: rules.EffectNarrows, Level: rules.ERR}

	level, comments := adjust.List{adjust.Webhook{}}.Apply(unsided)

	require.Equal(t, rules.ERR, level)
	require.Empty(t, comments)
}
