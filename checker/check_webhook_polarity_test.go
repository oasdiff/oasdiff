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

// A webhook's request is sent by the API and received by the API consumer, so
// it is judged as a response, and its responses as a request (#1160). The
// endpoint keeps the usual polarity.
func TestWebhookPolarity(t *testing.T) {
	changes := webhookPolarityChanges(t)
	for _, tc := range []struct {
		id, text          string
		endpoint, webhook checker.Level
	}{
		// sending a new required property breaks no consumer
		{checker.NewRequiredRequestPropertyId, "`environment`", checker.ERR, checker.INFO},
		// a consumer may rely on a required property, not an optional one
		{checker.RequestPropertyRemovedId, "`orderId`", checker.WARN, checker.ERR},
		{checker.RequestPropertyRemovedId, "`note`", checker.WARN, checker.INFO},
		// a consumer may not handle the new value
		{checker.RequestPropertyEnumValueAddedId, "`refunded`", checker.INFO, checker.ERR},
		// readOnly and writeOnly transitions keep the endpoint's level until
		// they are judged by who owns the data
		{checker.RequestRequiredPropertyBecameReadOnlyCheckId, "`createdAt`", checker.WARN, checker.WARN},
		// parameters and their properties follow the same rule as body properties
		{checker.RequestParameterRemovedId, "`X-Signature`", checker.WARN, checker.ERR},
		{checker.RequestParameterRemovedId, "`X-Trace`", checker.WARN, checker.INFO},
		{checker.RequestParameterPropertyRemovedId, "`region`", checker.WARN, checker.ERR},
		{checker.RequestParameterPropertyRemovedId, "`zone`", checker.WARN, checker.INFO},
		// the consumer produces the response, so requiring more of it breaks
		// consumers
		{checker.ResponseRequiredPropertyAddedId, "`ackId`", checker.INFO, checker.ERR},
		// parameters are swapped too: a new required header is one more value
		// the API sends, which breaks no consumer
		{checker.NewRequiredRequestParameterId, "`X-Request-Id`", checker.ERR, checker.INFO},
	} {
		require.Equal(t, tc.endpoint, changeAt(t, changes, tc.id, "/orders", tc.text).GetLevel(), "endpoint %s %s", tc.id, tc.text)
		require.Equal(t, tc.webhook, changeAt(t, changes, tc.id, "webhook:orderUpdated", tc.text).GetLevel(), "webhook %s %s", tc.id, tc.text)
	}
}

// The comment explains the reversed level. A removal says whether the element
// was required.
func TestWebhookPolarityComment(t *testing.T) {
	changes := webhookPolarityChanges(t)
	l := checker.NewDefaultLocalizer()
	webhookComment := "The operation is a webhook: the API provider sends its request and the API consumer receives it, so the request is judged as a response and the responses as a request."

	require.Equal(t, webhookComment, changeAt(t, changes, checker.NewRequiredRequestPropertyId, "webhook:orderUpdated", "`environment`").GetComment(l))
	removedIn := "The operation is a webhook: the API provider sends its request and the API consumer receives it. "
	require.Equal(t, removedIn+"The removed element was required, so a consumer may rely on it.",
		changeAt(t, changes, checker.RequestPropertyRemovedId, "webhook:orderUpdated", "`orderId`").GetComment(l))
	require.Equal(t, removedIn+"The removed element was optional, so a consumer could not rely on it.",
		changeAt(t, changes, checker.RequestPropertyRemovedId, "webhook:orderUpdated", "`note`").GetComment(l))

	// the endpoint is unchanged
	require.Empty(t, changeAt(t, changes, checker.NewRequiredRequestPropertyId, "/orders", "`environment`").GetComment(l))
	require.Empty(t, changeAt(t, changes, checker.RequestPropertyRemovedId, "/orders", "`note`").GetComment(l))
}

// A level set with --severity-levels is the caller's, so a webhook keeps it.
func TestWebhookPolarityOverriddenLevel(t *testing.T) {
	changes := webhookPolarityChanges(t, checker.WithSeverityLevels(map[string]checker.Level{checker.NewRequiredRequestPropertyId: checker.WARN}))
	change := changeAt(t, changes, checker.NewRequiredRequestPropertyId, "webhook:orderUpdated", "`environment`")
	require.Equal(t, checker.WARN, change.GetLevel())
	require.Empty(t, change.GetComment(checker.NewDefaultLocalizer()))
}

// webhookGuardsChanges runs every check over webhook_guards_{base,revision},
// which declare each operation as an endpoint and as a webhook.
func webhookGuardsChanges(t *testing.T, opts ...checker.Option) checker.Changes {
	t.Helper()
	s1, err := open("../data/checker/webhook_guards_base.yaml")
	require.NoError(t, err)
	s2, err := open("../data/checker/webhook_guards_revision.yaml")
	require.NoError(t, err)
	d, osm, err := diff.GetWithOperationsSourcesMap(diff.NewConfig(), s1, s2)
	require.NoError(t, err)
	return checker.CheckBackwardCompatibilityUntilLevel(allChecksConfig(opts...), d, osm, checker.INFO)
}

// A property is required if any schema that applies to its object requires
// it, a sibling allOf branch included, so its removal from a webhook is not
// judged optional. The allOf disclaimer caps it at a warning, as it does on
// the endpoint.
func TestWebhookPolarityAllOfRequired(t *testing.T) {
	changes := webhookGuardsChanges(t)
	l := checker.NewDefaultLocalizer()
	for _, tc := range []struct {
		id, text string
		level    checker.Level
	}{
		{checker.RequestPropertyRemovedId, "`allOf[#/components/schemas/Order]/orderId`", checker.WARN},
		{checker.RequestPropertyRemovedId, "`allOf[#/components/schemas/Order]/note`", checker.INFO},
		{checker.RequestParameterPropertyRemovedId, "`allOf[#/components/schemas/Meta]/region`", checker.WARN},
		{checker.RequestParameterPropertyRemovedId, "`allOf[#/components/schemas/Meta]/zone`", checker.INFO},
	} {
		change := changeAt(t, changes, tc.id, "webhook:orderUpdated", tc.text)
		require.Equal(t, tc.level, change.GetLevel(), tc.text)
		require.Equal(t, tc.level == checker.INFO, strings.Contains(change.GetComment(l), "The removed element was optional"), tc.text)
	}
}

// A property is required if the object it belongs to requires it, through
// any of its allOf branches (object.RequiredInBase). A oneOf variant's own
// requirement says nothing about another variant: Post requires its value,
// which Courier's removed value does not make required.
//
// A shared schema is reported once, through the reference the walk reaches
// first, and is required if any reference requires it: Address is reported at
// billing, which leaves line2 optional, while shipping requires it.
//
// One removal is judged optional although a consumer may rely on the
// property, and is recorded here until requiredness follows it: the oneOf and
// anyOf variants of the object are not read, and one of Parcel's variants
// requires weight.
func TestWebhookPolarityRequiredAcrossCompositions(t *testing.T) {
	changes := webhookGuardsChanges(t)
	for _, tc := range []struct {
		text  string
		level checker.Level
	}{
		{"`carrier/oneOf[#/components/schemas/Courier]/value`", checker.INFO},
		// required through shipping; the allOf disclaimer caps the error
		{"`billing/allOf[#/components/schemas/Address]/line2`", checker.WARN},
		// known gap: a consumer may rely on this
		{"`parcel/weight`", checker.INFO},
	} {
		require.Equal(t, tc.level, changeAt(t, changes, checker.RequestPropertyRemovedId, "webhook:shipmentSent", tc.text).GetLevel(), tc.text)
	}
}
