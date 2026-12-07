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

// A webhook's request is sent by the API and received by the subscriber, so
// it is judged as a response, and its responses as a request (#1160). The
// endpoint keeps the usual polarity.
func TestWebhookPolarity(t *testing.T) {
	changes := webhookPolarityChanges(t)
	for _, tc := range []struct {
		id, text          string
		endpoint, webhook checker.Level
	}{
		// sending a new required property breaks no subscriber
		{checker.NewRequiredRequestPropertyId, "`environment`", checker.ERR, checker.INFO},
		// removals have an unknown effect on the request side, so swapping
		// the sides alone keeps them a warning (decided in a follow-up)
		{checker.RequestPropertyRemovedId, "`orderId`", checker.WARN, checker.WARN},
		{checker.RequestPropertyRemovedId, "`note`", checker.WARN, checker.WARN},
		// a subscriber may not handle the new value
		{checker.RequestPropertyEnumValueAddedId, "`refunded`", checker.INFO, checker.ERR},
		// readOnly and writeOnly transitions keep the endpoint's level until
		// they are judged by who owns the data
		{checker.RequestRequiredPropertyBecameReadOnlyCheckId, "`createdAt`", checker.WARN, checker.WARN},
		// the subscriber produces the response, so requiring more of it breaks
		// subscribers
		{checker.ResponseRequiredPropertyAddedId, "`ackId`", checker.INFO, checker.ERR},
		// parameters are swapped too: a new required header is one more value
		// the API sends, which breaks no subscriber
		{checker.NewRequiredRequestParameterId, "`X-Request-Id`", checker.ERR, checker.INFO},
	} {
		require.Equal(t, tc.endpoint, changeAt(t, changes, tc.id, "/orders", tc.text).GetLevel(), "endpoint %s %s", tc.id, tc.text)
		require.Equal(t, tc.webhook, changeAt(t, changes, tc.id, "webhook:orderUpdated", tc.text).GetLevel(), "webhook %s %s", tc.id, tc.text)
	}
}

// The comment explains the reversed level.
func TestWebhookPolarityComment(t *testing.T) {
	changes := webhookPolarityChanges(t)
	l := checker.NewDefaultLocalizer()
	webhookComment := "The operation is a webhook: the API sends its request and the subscriber receives it, so the request is judged as a response and the responses as a request."

	require.Equal(t, webhookComment, changeAt(t, changes, checker.NewRequiredRequestPropertyId, "webhook:orderUpdated", "`environment`").GetComment(l))
	require.Equal(t, webhookComment, changeAt(t, changes, checker.RequestPropertyEnumValueAddedId, "webhook:orderUpdated", "`refunded`").GetComment(l))

	// the endpoint is unchanged
	require.Empty(t, changeAt(t, changes, checker.NewRequiredRequestPropertyId, "/orders", "`environment`").GetComment(l))
}

// A level set with --severity-levels is the caller's, so a webhook keeps it.
func TestWebhookPolarityOverriddenLevel(t *testing.T) {
	changes := webhookPolarityChanges(t, checker.WithSeverityLevels(map[string]checker.Level{checker.NewRequiredRequestPropertyId: checker.WARN}))
	change := changeAt(t, changes, checker.NewRequiredRequestPropertyId, "webhook:orderUpdated", "`environment`")
	require.Equal(t, checker.WARN, change.GetLevel())
	require.Empty(t, change.GetComment(checker.NewDefaultLocalizer()))
}
