package coverage_test

import (
	"testing"

	"github.com/oasdiff/oasdiff/checker/coverage"
	"github.com/oasdiff/oasdiff/checker/rules"
	"github.com/stretchr/testify/require"
)

func find(t *testing.T, edits []coverage.Edit, location, action string) coverage.Edit {
	t.Helper()
	for _, edit := range edits {
		if edit.Location == location && edit.Action == action {
			return edit
		}
	}
	t.Fatalf("no edit %s %s", location, action)
	return coverage.Edit{}
}

// a rule covers the edits its claim names, and only those
func TestAnalyze_Covered(t *testing.T) {
	edits := coverage.Analyze([]rules.Rule{{
		Id:        "test-rule",
		Locations: []string{"paths.*.*.requestBody.content.*.schema.maxLength:decrease"},
	}})

	covered := find(t, edits, "paths.*.*.requestBody.content.*.schema.maxLength", "decrease")
	require.Equal(t, coverage.Covered, covered.Status)
	require.Equal(t, []string{"test-rule"}, covered.Checks)
	require.Empty(t, covered.SuggestedId, "a covered edit needs no suggestion")
	require.Empty(t, covered.Reason)

	sibling := find(t, edits, "paths.*.*.requestBody.content.*.schema.maxLength", "increase")
	require.NotEqual(t, coverage.Covered, sibling.Status, "the claim names one action")
}

// an edit in a webhook is decided as the same edit in a path: the rule that
// claims the one covers the other, and so does the waiver. A rule that claims
// the webhook's own location comes first.
func TestAnalyze_WebhookAsPath(t *testing.T) {
	edits := coverage.Analyze([]rules.Rule{
		{Id: "path-rule", Locations: []string{"paths.*.*.requestBody.content.*.schema.maxLength:decrease", "paths.*:add"}},
		{Id: "webhook-rule", Locations: []string{"webhooks.*:add"}},
	})

	covered := find(t, edits, "webhooks.*.*.requestBody.content.*.schema.maxLength", "decrease")
	require.Equal(t, coverage.Covered, covered.Status)
	require.Equal(t, []string{"path-rule"}, covered.Checks)

	waived := find(t, edits, "webhooks.*.*.parameters.*.style", "change")
	require.Equal(t, coverage.Waived, waived.Status)
	require.Equal(t, find(t, edits, "paths.*.*.parameters.*.style", "change").Reason, waived.Reason)

	own := find(t, edits, "webhooks.*", "add")
	require.Equal(t, []string{"webhook-rule"}, own.Checks)
}

// an edit in the schema of a parameter that uses content is decided as the
// same edit in the schema of any other parameter. The rest of the content has
// a waiver of its own.
func TestAnalyze_ContentParameterAsSchema(t *testing.T) {
	edits := coverage.Analyze([]rules.Rule{{
		Id:        "parameter-rule",
		Locations: []string{"paths.*.*.parameters.*.schema.maxLength:decrease"},
	}})

	covered := find(t, edits, "paths.*.*.parameters.*.content.*.schema.maxLength", "decrease")
	require.Equal(t, coverage.Covered, covered.Status)
	require.Equal(t, []string{"parameter-rule"}, covered.Checks)

	webhook := find(t, edits, "webhooks.*.*.parameters.*.content.*.schema.maxLength", "decrease")
	require.Equal(t, coverage.Covered, webhook.Status)

	mediaType := find(t, edits, "paths.*.*.parameters.*.content.*", "remove")
	require.Equal(t, coverage.Waived, mediaType.Status)
	require.NotEqual(t, find(t, edits, "paths.*.*.parameters.*.schema", "unset").Reason, mediaType.Reason)
}

// an edit no rule claims and no waiver explains fails the audit, and carries
// a suggested id for the check that would cover it. Removing a path is
// checked in practice, so no waiver accounts for it: passing no rules is
// what leaves it uncovered here.
func TestAnalyze_Uncovered(t *testing.T) {
	edits := coverage.Analyze(nil)

	uncovered := find(t, edits, "paths.*", "remove")
	require.Equal(t, coverage.Uncovered, uncovered.Status)
	require.Empty(t, uncovered.Checks)
	require.Equal(t, "api-path-removed", uncovered.SuggestedId)
}

// a waiver explains an unchecked edit; only an open waiver implies a check
// that could exist. Both edits below are waived whatever rules are passed,
// since a waiver exists exactly where the checks do not.
func TestAnalyze_Waived(t *testing.T) {
	edits := coverage.Analyze(nil)

	open := find(t, edits, "paths.*.*.parameters.*.style", "change")
	require.Equal(t, coverage.Waived, open.Status)
	require.Equal(t, coverage.CategoryOpen, open.Category)
	require.NotEmpty(t, open.Reason)
	require.Equal(t, "request-parameter-style-changed", open.SuggestedId)

	resolved := find(t, edits, "components.schemas.*.maxLength", "decrease")
	require.Equal(t, coverage.Waived, resolved.Status)
	require.Equal(t, coverage.CategoryResolvedAtUsage, resolved.Category)
	require.Empty(t, resolved.SuggestedId, "the check belongs at the usage sites, which have their own edits")
}

// an edit that cannot change which payloads are valid expects no check
func TestAnalyze_NonContract(t *testing.T) {
	edits := coverage.Analyze(nil)

	for _, tc := range []struct{ location, action, reason string }{
		{"paths.*.*.description", "change", "annotation: documentation-only field"},
		{"paths.*.*.x-*", "change", "specification extension"},
		{"paths.*.*.servers.*.url", "change", "server URLs are deployment metadata, not part of the request/response contract"},
	} {
		edit := find(t, edits, tc.location, tc.action)
		require.Equal(t, coverage.NonContract, edit.Status, tc.location)
		require.Equal(t, tc.reason, edit.Reason, tc.location)
		require.Empty(t, edit.SuggestedId, tc.location)
	}
}

// every edit is decided, and the polarity travels with it
func TestAnalyze_EveryEditDecided(t *testing.T) {
	edits := coverage.Analyze(nil)
	require.NotEmpty(t, edits)

	for _, edit := range edits {
		require.Contains(t,
			[]coverage.Status{coverage.Covered, coverage.Uncovered, coverage.Waived, coverage.NonContract},
			edit.Status, edit.Location)
		require.NotEmpty(t, edit.Polarity, edit.Location)
	}
}
