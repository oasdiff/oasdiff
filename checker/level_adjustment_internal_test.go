package checker

import (
	"testing"

	"github.com/getkin/kin-openapi/openapi3"
	"github.com/oasdiff/oasdiff/checker/internal/adjust"
	"github.com/stretchr/testify/require"
)

// localizedId stands in for a localizer: a comment reads as its id.
func localizedId(id string, _ ...any) string {
	return id
}

// The adjustments are applied in one order, whatever order they were found
// in, so the level and the comments do not depend on the walk.
func TestAdjustLevel_OrderFoundInDoesNotMatter(t *testing.T) {
	change := ApiChange{Id: RequestPropertyEnumValueRemovedId, Level: ERR}.WithRule(rulesById()[RequestPropertyEnumValueRemovedId])

	negatedFirst := change.WithAdjustments(adjust.List{adjust.Negation{}, adjust.Guard(GuardReadOnly), adjust.Webhook{}})
	negatedLast := change.WithAdjustments(adjust.List{adjust.Webhook{}, adjust.Guard(GuardReadOnly), adjust.Negation{}})

	require.Equal(t, negatedFirst.AdjustLevel(), negatedLast.AdjustLevel())
	require.Equal(t, adjust.WebhookCommentId+" "+adjust.NegatedCommentId, negatedFirst.AdjustLevel().GetComment(localizedId))
}

// A change under `not` in a webhook is reversed twice, and each reversal
// explains itself.
func TestAdjustLevel_WebhookUnderNot(t *testing.T) {
	change := NewApiChange(RequestPropertyEnumValueAddedId, NewConfig(GetAllChecks()), nil, "check-comment", nil, &openapi3.Operation{}, "POST", webhookPathPrefix+"orderUpdated").WithAdjustments(adjust.List{adjust.Negation{}})

	adjusted := change.AdjustLevel()

	require.Equal(t, INFO, adjusted.Level)
	require.Equal(t, adjust.WebhookCommentId+" "+adjust.NegatedCommentId, adjusted.GetComment(localizedId))
}

// An adjustment that leaves the level as it was adds no comment, and the
// check's own comment stays.
func TestAdjustLevel_UnchangedLevelKeepsCheckComment(t *testing.T) {
	// writeOnly says nothing about a request
	change := ApiChange{Id: RequestPropertyEnumValueRemovedId, Level: ERR, Comment: "check-comment"}.WithRule(rulesById()[RequestPropertyEnumValueRemovedId]).WithAdjustments(adjust.List{adjust.Guard(GuardWriteOnly)})

	adjusted := change.AdjustLevel()

	require.Equal(t, ERR, adjusted.Level)
	require.Equal(t, "check-comment", adjusted.GetComment(localizedId))
}

// A guard the check removed does not lower the level.
func TestWithoutGuard(t *testing.T) {
	change := ApiChange{Id: RequestPropertyEnumValueRemovedId, Level: ERR}.WithRule(rulesById()[RequestPropertyEnumValueRemovedId]).WithAdjustments(adjust.List{adjust.Guard(GuardReadOnly), adjust.Guard(GuardWriteOnly)})

	require.Equal(t, INFO, change.AdjustLevel().Level)
	require.Equal(t, ERR, change.WithoutAdjustment(adjust.Guard(GuardReadOnly)).AdjustLevel().Level)
}

// Applying the adjustments a second time gives the same change.
func TestAdjustLevel_Twice(t *testing.T) {
	once := ApiChange{Id: RequestPropertyEnumValueRemovedId, Level: ERR, Comment: "check-comment"}.WithRule(rulesById()[RequestPropertyEnumValueRemovedId]).WithAdjustments(adjust.List{adjust.Negation{}, adjust.Guard(GuardReadOnly)}).AdjustLevel()

	require.Equal(t, once, once.AdjustLevel())
}

// A change created for a path does not get the webhook adjustment.
func TestNewApiChange_PathHasNoWebhookAdjustment(t *testing.T) {
	config := NewConfig(GetAllChecks())
	inPath := NewApiChange(RequestPropertyEnumValueAddedId, config, nil, "", nil, &openapi3.Operation{}, "POST", "/orders")
	inWebhook := NewApiChange(RequestPropertyEnumValueAddedId, config, nil, "", nil, &openapi3.Operation{}, "POST", webhookPathPrefix+"orderUpdated")

	// adding an adjustment that a change already has leaves it as it is
	webhook := adjust.List{adjust.Webhook{}}
	require.NotEqual(t, inPath, inPath.WithAdjustments(webhook))
	require.Equal(t, inWebhook, inWebhook.WithAdjustments(webhook))
}

// A rule on neither side of the wire, such as webhook-removed, is judged the
// same in a webhook.
func TestAdjustLevel_WebhookKeepsUnsidedRules(t *testing.T) {
	rule := rulesById()[WebhookRemovedId]

	level, comments := adjust.List{adjust.Webhook{}}.Apply(*rule)

	require.Equal(t, rule.Level, level)
	require.Empty(t, comments)
}

// An adjustment that changes nothing leaves the level the change has, which
// need not be the one the law derives: a rule may state another level (see
// severityDeviations), and a check may set one.
func TestAdjustLevel_UnchangedLevelIsNotRederived(t *testing.T) {
	// the law derives error for this rule, and writeOnly says nothing about a request
	change := ApiChange{Id: RequestPropertyEnumValueRemovedId, Level: WARN}.WithRule(rulesById()[RequestPropertyEnumValueRemovedId]).WithAdjustments(adjust.List{adjust.Guard(GuardWriteOnly)})

	require.Equal(t, WARN, change.AdjustLevel().Level)
}
