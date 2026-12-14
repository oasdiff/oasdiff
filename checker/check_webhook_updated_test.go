package checker_test

import (
	"testing"

	"github.com/oasdiff/oasdiff/checker"
	"github.com/oasdiff/oasdiff/diff"
	"github.com/oasdiff/oasdiff/load"
	"github.com/stretchr/testify/require"
)

// adding and removing webhooks
func TestWebhookAddedAndRemoved(t *testing.T) {
	s1, err := open("../data/checker/webhook_base.yaml")
	require.NoError(t, err)
	s2, err := open("../data/checker/webhook_revision.yaml")
	require.NoError(t, err)

	d, osm, err := diff.GetWithOperationsSourcesMap(diff.NewConfig(), s1, s2)
	require.NoError(t, err)
	errs := checker.CheckBackwardCompatibilityUntilLevel(singleCheckConfig(checker.WebhookUpdatedCheck), d, osm, checker.INFO)
	require.Len(t, errs, 2)
	requireComponentChanges(t, []checker.ComponentChange{{
		Id:        checker.WebhookRemovedId,
		Args:      []any{"orderDeleted"},
		Level:     checker.ERR,
		Component: checker.ComponentWebhooks,
	}, {
		Id:        checker.WebhookAddedId,
		Args:      []any{"orderUpdated"},
		Level:     checker.INFO,
		Component: checker.ComponentWebhooks,
	}}, errs)
}

// no webhook changes
func TestWebhookNoChanges(t *testing.T) {
	s1, err := open("../data/checker/webhook_base.yaml")
	require.NoError(t, err)
	s2, err := open("../data/checker/webhook_base.yaml")
	require.NoError(t, err)

	d, osm, err := diff.GetWithOperationsSourcesMap(diff.NewConfig(), s1, s2)
	require.NoError(t, err)
	errs := checker.CheckBackwardCompatibilityUntilLevel(singleCheckConfig(checker.WebhookUpdatedCheck), d, osm, checker.INFO)
	require.Empty(t, errs)
}

// composed mode reports a webhook removed from the specs
func TestWebhookRemovedComposed(t *testing.T) {
	paths, err := open("../data/composed/webhooks/spec1.yaml")
	require.NoError(t, err)
	webhooks, err := open("../data/composed/webhooks/spec2.yaml")
	require.NoError(t, err)

	d, osm, err := diff.GetPathsDiff(diff.NewConfig(), []*load.SpecInfo{paths, webhooks}, []*load.SpecInfo{paths})
	require.NoError(t, err)
	errs := checker.CheckBackwardCompatibilityUntilLevel(singleCheckConfig(checker.WebhookUpdatedCheck), d, osm, checker.INFO)
	requireComponentChanges(t, []checker.ComponentChange{{
		Id:        checker.WebhookRemovedId,
		Args:      []any{"pet.updated"},
		Level:     checker.ERR,
		Component: checker.ComponentWebhooks,
	}}, errs)
}
