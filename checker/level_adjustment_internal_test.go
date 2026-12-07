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
	change := ApiChange{Id: RequestPropertyEnumValueRemovedId, Level: ERR}

	negatedFirst := change.withNegated(true).withGuards([]Guard{GuardReadOnly})
	negatedFirst.adjustments = negatedFirst.adjustments.With(adjust.Webhook{})

	negatedLast := change
	negatedLast.adjustments = negatedLast.adjustments.With(adjust.Webhook{})
	negatedLast = negatedLast.withGuards([]Guard{GuardReadOnly}).withNegated(true)

	require.Equal(t, negatedFirst.adjustLevel(), negatedLast.adjustLevel())
	require.Equal(t, WebhookCommentId+" "+NegatedCommentId, negatedFirst.adjustLevel().GetComment(localizedId))
}

// A change under `not` in a webhook is reversed twice, and each reversal
// explains itself.
func TestAdjustLevel_WebhookUnderNot(t *testing.T) {
	change := NewApiChange(RequestPropertyEnumValueAddedId, NewConfig(GetAllChecks()), nil, "check-comment", nil, &openapi3.Operation{}, "POST", webhookPathPrefix+"orderUpdated").withNegated(true)

	adjusted := change.adjustLevel()

	require.Equal(t, INFO, adjusted.Level)
	require.Equal(t, WebhookCommentId+" "+NegatedCommentId, adjusted.GetComment(localizedId))
}

// An adjustment that leaves the level as it was adds no comment, and the
// check's own comment stays.
func TestAdjustLevel_UnchangedLevelKeepsCheckComment(t *testing.T) {
	// writeOnly says nothing about a request
	change := ApiChange{Id: RequestPropertyEnumValueRemovedId, Level: ERR, Comment: "check-comment"}.withGuards([]Guard{GuardWriteOnly})

	adjusted := change.adjustLevel()

	require.Equal(t, ERR, adjusted.Level)
	require.Equal(t, "check-comment", adjusted.GetComment(localizedId))
}

// A guard the check removed does not lower the level.
func TestWithoutGuard(t *testing.T) {
	change := ApiChange{Id: RequestPropertyEnumValueRemovedId, Level: ERR}.withGuards([]Guard{GuardReadOnly, GuardWriteOnly})

	require.Equal(t, INFO, change.adjustLevel().Level)
	require.Equal(t, ERR, change.withoutGuard(GuardReadOnly).adjustLevel().Level)
}

// Applying the adjustments a second time gives the same change.
func TestAdjustLevel_Twice(t *testing.T) {
	once := ApiChange{Id: RequestPropertyEnumValueRemovedId, Level: ERR, Comment: "check-comment"}.withNegated(true).withGuards([]Guard{GuardReadOnly}).adjustLevel()

	require.Equal(t, once, once.adjustLevel())
}

// A change created for a path does not get the webhook adjustment.
func TestNewApiChange_PathHasNoWebhookAdjustment(t *testing.T) {
	config := NewConfig(GetAllChecks())
	inPath := NewApiChange(RequestPropertyEnumValueAddedId, config, nil, "", nil, &openapi3.Operation{}, "POST", "/orders")
	inWebhook := NewApiChange(RequestPropertyEnumValueAddedId, config, nil, "", nil, &openapi3.Operation{}, "POST", webhookPathPrefix+"orderUpdated")

	require.Empty(t, inPath.adjustments)
	require.Equal(t, adjust.List{adjust.Webhook{}}, inWebhook.adjustments)
}
