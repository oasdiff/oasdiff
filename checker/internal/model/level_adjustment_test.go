package model

import (
	"testing"

	"github.com/getkin/kin-openapi/openapi3"
	"github.com/oasdiff/oasdiff/checker/internal/adjust"
	"github.com/oasdiff/oasdiff/checker/rules"
	"github.com/stretchr/testify/require"
)

// localizedId stands in for a localizer: a comment reads as its id.
func localizedId(id string, _ ...any) string {
	return id
}

var (
	// a rule whose change accepts fewer requests, such as an enum value removed
	narrowsRequest = &rules.Rule{Id: "narrows-request", Level: rules.ERR, Direction: rules.DirectionRequest, Effect: rules.EffectNarrows}
	// a rule whose change accepts more requests, such as an enum value added
	widensRequest = &rules.Rule{Id: "widens-request", Level: rules.INFO, Direction: rules.DirectionRequest, Effect: rules.EffectWidens}
)

// The adjustments are applied in one order, whatever order they were found
// in, so the level and the comments do not depend on the walk.
func TestAdjustLevel_OrderFoundInDoesNotMatter(t *testing.T) {
	change := ApiChange{Id: narrowsRequest.Id, Level: rules.ERR, rule: narrowsRequest}

	negatedFirst := change.WithAdjustments(adjust.List{adjust.Negation{}, adjust.Guard(rules.GuardReadOnly), adjust.Webhook{}})
	negatedLast := change.WithAdjustments(adjust.List{adjust.Webhook{}, adjust.Guard(rules.GuardReadOnly), adjust.Negation{}})

	require.Equal(t, negatedFirst.adjustLevel(), negatedLast.adjustLevel())
	require.Equal(t, adjust.WebhookCommentId+" "+adjust.NegatedCommentId, negatedFirst.adjustLevel().GetComment(localizedId))
}

// A change under `not` in a webhook is reversed twice, and each reversal
// explains itself.
func TestAdjustLevel_WebhookUnderNot(t *testing.T) {
	config := NewConfig(nil, map[string]*rules.Rule{widensRequest.Id: widensRequest})
	change := NewApiChange(widensRequest.Id, config, nil, "check-comment", nil, &openapi3.Operation{}, "POST", "orderUpdated", true).WithAdjustments(adjust.List{adjust.Negation{}})

	adjusted := change.adjustLevel()

	require.Equal(t, rules.INFO, adjusted.Level)
	require.Equal(t, adjust.WebhookCommentId+" "+adjust.NegatedCommentId, adjusted.GetComment(localizedId))
}

// An adjustment that leaves the level as it was adds no comment, and the
// check's own comment stays.
func TestAdjustLevel_UnchangedLevelKeepsCheckComment(t *testing.T) {
	// writeOnly says nothing about a request
	change := ApiChange{Id: narrowsRequest.Id, Level: rules.ERR, Comment: "check-comment", rule: narrowsRequest}.WithAdjustments(adjust.List{adjust.Guard(rules.GuardWriteOnly)})

	adjusted := change.adjustLevel()

	require.Equal(t, rules.ERR, adjusted.Level)
	require.Equal(t, "check-comment", adjusted.GetComment(localizedId))
}

// A guard the check removed does not lower the level.
func TestWithoutGuard(t *testing.T) {
	change := ApiChange{Id: narrowsRequest.Id, Level: rules.ERR, rule: narrowsRequest}.WithAdjustments(adjust.List{adjust.Guard(rules.GuardReadOnly), adjust.Guard(rules.GuardWriteOnly)})

	require.Equal(t, rules.INFO, change.adjustLevel().Level)
	require.Equal(t, rules.ERR, change.WithoutAdjustment(adjust.Guard(rules.GuardReadOnly)).adjustLevel().Level)
}

// Applying the adjustments a second time gives the same change.
func TestAdjustLevel_Twice(t *testing.T) {
	once := ApiChange{Id: narrowsRequest.Id, Level: rules.ERR, Comment: "check-comment", rule: narrowsRequest}.WithAdjustments(adjust.List{adjust.Negation{}, adjust.Guard(rules.GuardReadOnly)}).adjustLevel()

	require.Equal(t, once, once.adjustLevel())
}

// That a change is in a webhook is told to NewApiChange. It is not read from
// the path, which is only what the change is printed with.
func TestNewApiChange_Webhook(t *testing.T) {
	config := NewConfig(nil, map[string]*rules.Rule{widensRequest.Id: widensRequest})
	inWebhook := NewApiChange(widensRequest.Id, config, nil, "", nil, &openapi3.Operation{}, "POST", "orderUpdated", true)
	inPath := NewApiChange(widensRequest.Id, config, nil, "", nil, &openapi3.Operation{}, "POST", "webhook:orderUpdated", false)

	require.Equal(t, "webhook:orderUpdated", inWebhook.Path)
	require.Equal(t, adjust.List{adjust.Webhook{}}, inWebhook.adjustments)
	require.Empty(t, inPath.adjustments)
}

// An adjustment that changes nothing leaves the level the change has, which
// need not be the one the law derives: a rule may state another level, and a
// check may set one.
func TestAdjustLevel_UnchangedLevelIsNotRederived(t *testing.T) {
	// the law derives error for this rule, and writeOnly says nothing about a request
	change := ApiChange{Id: narrowsRequest.Id, Level: rules.WARN, rule: narrowsRequest}.WithAdjustments(adjust.List{adjust.Guard(rules.GuardWriteOnly)})

	require.Equal(t, rules.WARN, change.adjustLevel().Level)
}
