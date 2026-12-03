package checker

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestWebhookRuleKeepsUnsidedRules(t *testing.T) {
	rule := ruleById()[WebhookRemovedId]
	require.Equal(t, rule.Rule, webhookRule(rule).Rule)
}
