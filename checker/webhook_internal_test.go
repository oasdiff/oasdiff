package checker

import (
	"testing"

	"github.com/oasdiff/oasdiff/checker/internal/adjust"
	"github.com/oasdiff/oasdiff/checker/rules"
	"github.com/stretchr/testify/require"
)

// webhookUnknownEffects records, for each request rule whose effect is
// unknown, its level in a webhook when what it changes was required, and why. Swapping the sides alone leaves
// such a rule a warning, so each needs a decision before it ships. The
// readOnly and writeOnly transitions keep their endpoint level in a webhook,
// so they are not listed.
var webhookUnknownEffects = map[string]struct {
	level  Level
	reason string
}{
	RequestPropertyRemovedId:          {ERR, "a consumer may rely on a required property; an optional one is info"},
	RequestParameterRemovedId:         {ERR, "a consumer may rely on a required parameter; an optional one is info"},
	RequestParameterPropertyRemovedId: {ERR, "a consumer may rely on a required parameter property; an optional one is info"},
	RequestPropertyRemovedWithDeprecationId: {INFO, "the deprecation was honored (sanctioned guard), " +
		"as for response-required-property-removed-with-deprecation"},
	RequestParameterPropertyRemovedWithDeprecationId: {INFO, "same as request-property-removed-with-deprecation"},
	RequestParameterPatternChangedId:                 {WARN, "a changed pattern may accept or reject old values; response-property-pattern-changed is a warning too"},
	RequestPropertyPatternChangedId:                  {WARN, "same as request-parameter-pattern-changed"},
	RequestParameterPropertyTypeChangedId:            {WARN, "the warning comes from the ways a parameter object can be serialized, which do not depend on the side"},
	RequestBodyWrappedInOneOfOriginalPreservedId: {WARN, "whether the alternatives overlap is unknown on either side; " +
		"response-body-wrapped-in-one-of-original-preserved is a warning too"},
	RequestBodyMediaTypeNameChangedId:   {WARN, "a media type that changed in more than one way is not ordered on either side; response-media-type-name-changed is a warning too"},
	RequestBodyPrefixItemsAddedId:       {WARN, "the response-side prefixItems rules are warnings too"},
	RequestBodyPrefixItemsRemovedId:     {WARN, "the response-side prefixItems rules are warnings too"},
	RequestPropertyPrefixItemsAddedId:   {WARN, "the response-side prefixItems rules are warnings too"},
	RequestPropertyPrefixItemsRemovedId: {WARN, "the response-side prefixItems rules are warnings too"},
}

// needsWebhookDecision reports whether swapping the sides alone does not
// decide the rule's level in a webhook: a request rule whose effect is
// unknown is a warning on either side.
func needsWebhookDecision(rule rules.Rule) bool {
	return rule.Direction == DirectionRequest && rule.Effect == EffectUnknown && rule.Kind != KindMutability
}

func TestWebhookUnknownEffectDecisions(t *testing.T) {
	for _, rule := range GetAllRules() {
		if !needsWebhookDecision(rule.Rule) {
			continue
		}
		want, ok := webhookUnknownEffects[rule.Id]
		require.True(t, ok, "%s: add its level in a webhook and why to webhookUnknownEffects", rule.Id)
		level, _ := adjust.List{}.With(adjust.Webhook{}).With(adjust.Removal{Required: true}).Apply(rule.Rule)
		require.Equal(t, want.level, level, "%s: %s", rule.Id, want.reason)
	}
	for id := range webhookUnknownEffects {
		rule, ok := rulesById()[id]
		require.True(t, ok && needsWebhookDecision(*rule), "%s: stale webhookUnknownEffects entry", id)
	}
}
