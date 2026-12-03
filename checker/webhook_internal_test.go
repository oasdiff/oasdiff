package checker

import (
	"testing"

	"github.com/oasdiff/oasdiff/checker/internal/adjust"
	"github.com/stretchr/testify/require"
)

// webhookUnknownEffects records, for each request rule whose effect is
// unknown, its level in a webhook and why. Swapping the sides alone leaves
// such a rule a warning, so each needs a decision before it ships. The
// readOnly and writeOnly transitions keep their endpoint level in a webhook,
// so they are not listed.
var webhookUnknownEffects = map[string]struct {
	level  Level
	reason string
}{
	RequestPropertyRemovedId:          {ERR, "a subscriber may rely on a property it was sent; GuardOptional makes an optional one info"},
	RequestParameterRemovedId:         {ERR, "a subscriber may rely on a parameter it was sent; GuardOptional makes an optional one info"},
	RequestParameterPropertyRemovedId: {ERR, "a subscriber may rely on a parameter property it was sent; GuardOptional makes an optional one info"},
	RequestPropertyRemovedWithDeprecationId: {INFO, "the deprecation was honored (sanctioned guard), " +
		"as for response-required-property-removed-with-deprecation"},
	RequestParameterPatternChangedId:      {WARN, "a changed pattern may accept or reject old values; response-property-pattern-changed is a warning too"},
	RequestPropertyPatternChangedId:       {WARN, "same as request-parameter-pattern-changed"},
	RequestParameterPropertyTypeChangedId: {WARN, "the warning comes from the ways a parameter object can be serialized, which do not depend on the side"},
	RequestBodyWrappedInOneOfOriginalPreservedId: {WARN, "whether the alternatives overlap is unknown on either side; " +
		"response-body-wrapped-in-one-of-original-preserved is a warning too"},
	RequestBodyPrefixItemsAddedId:       {WARN, "the response-side prefixItems rules are warnings too"},
	RequestBodyPrefixItemsRemovedId:     {WARN, "the response-side prefixItems rules are warnings too"},
	RequestPropertyPrefixItemsAddedId:   {WARN, "the response-side prefixItems rules are warnings too"},
	RequestPropertyPrefixItemsRemovedId: {WARN, "the response-side prefixItems rules are warnings too"},
}

// needsWebhookDecision reports whether swapping the sides alone does not
// decide the rule's level in a webhook: a request rule whose effect is
// unknown is a warning on either side.
func needsWebhookDecision(rule BackwardCompatibilityRule) bool {
	return rule.Direction == DirectionRequest && rule.Effect == EffectUnknown && rule.Kind != KindMutability
}

func TestWebhookUnknownEffectDecisions(t *testing.T) {
	for _, rule := range GetAllRules() {
		if !needsWebhookDecision(rule) {
			continue
		}
		want, ok := webhookUnknownEffects[rule.Id]
		require.True(t, ok, "%s: add its level in a webhook and why to webhookUnknownEffects", rule.Id)
		level, _ := adjust.List{adjust.Webhook{}}.Apply(rule.Rule)
		require.Equal(t, want.level, level, "%s: %s", rule.Id, want.reason)
	}
	for id := range webhookUnknownEffects {
		require.True(t, needsWebhookDecision(ruleById()[id]), "%s: stale webhookUnknownEffects entry", id)
	}
}
