package checker_test

import (
	"testing"

	"github.com/oasdiff/oasdiff/checker"
	"github.com/oasdiff/oasdiff/diff"
	"github.com/oasdiff/oasdiff/load"
	"github.com/stretchr/testify/require"
)

// composed mode reports a webhook removed from the specs
func TestWebhookRemovedComposed(t *testing.T) {
	paths, err := open("../data/composed/webhooks/spec1.yaml")
	require.NoError(t, err)
	webhooks, err := open("../data/composed/webhooks/spec2.yaml")
	require.NoError(t, err)

	d, osm, err := diff.GetPathsDiff(diff.NewConfig(), []*load.SpecInfo{paths, webhooks}, []*load.SpecInfo{paths})
	require.NoError(t, err)
	errs := checker.CheckBackwardCompatibilityUntilLevel(singleCheckConfig(checker.WebhookUpdatedCheck), d, osm, checker.INFO)
	require.Len(t, errs, 1)
	require.Equal(t, checker.WebhookRemovedId, errs[0].GetId())
	require.Equal(t, checker.ERR, errs[0].GetLevel())
	require.Equal(t, []any{"pet.updated"}, errs[0].GetArgs())
}
