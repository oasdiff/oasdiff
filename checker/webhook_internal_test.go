package checker

import (
	"testing"

	"github.com/oasdiff/oasdiff/checker/internal/adjust"
	"github.com/stretchr/testify/require"
)

func TestWebhookAdjustmentKeepsUnsidedRules(t *testing.T) {
	rule := ruleById()[WebhookRemovedId]
	level, comments := adjust.List{adjust.Webhook{}}.Apply(rule.Rule)
	require.Equal(t, rule.DerivedLevel(), level)
	require.Empty(t, comments)
}
