package checker_test

import (
	"strings"
	"testing"

	"github.com/oasdiff/oasdiff/checker"
	"github.com/oasdiff/oasdiff/diff"
	"github.com/stretchr/testify/require"
)

// webhookPolarityChanges runs every check over the same operation declared
// as the endpoint POST /orders and as the webhook orderUpdated.
func webhookPolarityChanges(t *testing.T, opts ...checker.Option) checker.Changes {
	t.Helper()
	s1, err := open("../data/checker/webhook_polarity_base.yaml")
	require.NoError(t, err)
	s2, err := open("../data/checker/webhook_polarity_revision.yaml")
	require.NoError(t, err)
	d, osm, err := diff.GetWithOperationsSourcesMap(diff.NewConfig(), s1, s2)
	require.NoError(t, err)
	return checker.CheckBackwardCompatibilityUntilLevel(allChecksConfig(opts...), d, osm, checker.INFO)
}

// changeAt returns the change with the given id, path, and text fragment.
func changeAt(t *testing.T, changes checker.Changes, id, path, text string) checker.Change {
	t.Helper()
	l := checker.NewDefaultLocalizer()
	for _, c := range changes {
		if c.GetId() == id && c.GetPath() == path && strings.Contains(c.GetUncolorizedText(l), text) {
			return c
		}
	}
	require.Failf(t, "change not found", "%s at %s with %q", id, path, text)
	return nil
}

// A level set with --severity-levels is the caller's, so a webhook keeps it.
func TestWebhookPolarityOverriddenLevel(t *testing.T) {
	changes := webhookPolarityChanges(t, checker.WithSeverityLevels(map[string]checker.Level{checker.NewRequiredRequestPropertyId: checker.WARN}))
	change := changeAt(t, changes, checker.NewRequiredRequestPropertyId, "webhook:orderUpdated", "`environment`")
	require.Equal(t, checker.WARN, change.GetLevel())
	require.Empty(t, change.GetComment(checker.NewDefaultLocalizer()))
}
