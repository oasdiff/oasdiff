package checker

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestWebhookAdjustmentKeepsUnsidedRules(t *testing.T) {
	rule := ruleById()[WebhookRemovedId]
	require.Equal(t, judgmentOf(rule), webhookAdjustment{}.adjust(rule, judgmentOf(rule)))
}
