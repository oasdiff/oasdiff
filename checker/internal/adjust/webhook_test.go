package adjust_test

import (
	"testing"

	"github.com/oasdiff/oasdiff/checker/internal/adjust"
	"github.com/oasdiff/oasdiff/checker/rules"
	"github.com/stretchr/testify/require"
)

// In a webhook the subscriber reads the request, so removing an element of it
// widens what the subscriber receives: an error, unless the element was
// optional. A removal under `not` has the reverse effect.
func TestWebhook_RequestRemoval(t *testing.T) {
	removal := rules.Rule{Direction: rules.DirectionRequest, Kind: rules.KindExistence, Effect: rules.EffectUnknown, Level: rules.WARN}

	level, comments := adjust.List{adjust.Webhook{}}.Apply(removal)
	require.Equal(t, rules.ERR, level)
	require.Equal(t, []string{adjust.WebhookCommentId}, comments)

	level, comments = adjust.List{adjust.Webhook{}, adjust.Guard(rules.GuardOptional)}.Apply(removal)
	require.Equal(t, rules.INFO, level)
	require.Equal(t, []string{adjust.WebhookCommentId, "optional-comment"}, comments)

	level, _ = adjust.List{adjust.Webhook{}, adjust.Negation{}}.Apply(removal)
	require.Equal(t, rules.INFO, level)

	// on an endpoint the effect stays unknown, optional or not
	level, comments = adjust.List{adjust.Guard(rules.GuardOptional)}.Apply(removal)
	require.Equal(t, rules.WARN, level)
	require.Empty(t, comments)
}

// In a webhook the API sends the request, so an object with
// additionalProperties: false rejects nothing that was removed from it: the
// removal is judged as a removal. The same holds for a property added to a
// webhook response, which the API receives.
func TestWebhook_AdditionalPropertiesFalse(t *testing.T) {
	removal := rules.Rule{Direction: rules.DirectionRequest, Kind: rules.KindExistence, Effect: rules.EffectUnknown, Level: rules.WARN}

	level, comments := adjust.List{adjust.Webhook{}, adjust.AdditionalPropertiesFalse{}}.Apply(removal)
	require.Equal(t, rules.ERR, level)
	require.Equal(t, []string{adjust.WebhookCommentId}, comments)

	level, comments = adjust.List{adjust.Webhook{}, adjust.AdditionalPropertiesFalse{}, adjust.Guard(rules.GuardOptional)}.Apply(removal)
	require.Equal(t, rules.INFO, level)
	require.Equal(t, []string{adjust.WebhookCommentId, "optional-comment"}, comments)

	added := rules.Rule{Direction: rules.DirectionResponse, Kind: rules.KindExistence, Effect: rules.EffectNone, Level: rules.INFO}
	level, comments = adjust.List{adjust.Webhook{}, adjust.AdditionalPropertiesFalse{}}.Apply(added)
	require.Equal(t, rules.INFO, level)
	require.Empty(t, comments)
}

// A change whose effect is unknown is judged only for removals: anything else
// stays a warning on either side.
func TestWebhook_UnknownEffectOtherThanRemoval(t *testing.T) {
	rule := rules.Rule{Direction: rules.DirectionRequest, Kind: rules.KindConstraints, Effect: rules.EffectUnknown, Level: rules.WARN}

	level, comments := adjust.List{adjust.Webhook{}}.Apply(rule)
	require.Equal(t, rules.WARN, level)
	require.Empty(t, comments)
}
