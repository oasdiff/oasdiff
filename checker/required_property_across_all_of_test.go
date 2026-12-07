package checker_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/oasdiff/oasdiff/checker"
	"github.com/oasdiff/oasdiff/diff"
)

// changeLevelsById returns the level of the changes between the two fixtures,
// by id. A query parameter and a header can report the same id.
func changeLevelsById(t *testing.T, baseFile, revisionFile string) map[string]checker.Level {
	t.Helper()
	base, err := open("../data/checker/" + baseFile + ".yaml")
	require.NoError(t, err)
	revision, err := open("../data/checker/" + revisionFile + ".yaml")
	require.NoError(t, err)
	d, sources, err := diff.GetWithOperationsSourcesMap(diff.NewConfig(), base, revision)
	require.NoError(t, err)

	result := map[string]checker.Level{}
	for _, change := range checker.CheckBackwardCompatibilityUntilLevel(allChecksConfig(), d, sources, checker.INFO) {
		if level, ok := result[change.GetId()]; ok {
			require.Equal(t, level, change.GetLevel(), change.GetId())
		}
		result[change.GetId()] = change.GetLevel()
	}
	return result
}

// One allOf branch declares a property and another branch requires it, in a
// request body, a query parameter, a request header and a response. The
// request levels are capped at warning by the allOf disclaimer.
func TestRequiredPropertyAddedAcrossAllOf(t *testing.T) {
	require.Equal(t, map[string]checker.Level{
		checker.NewRequiredRequestPropertyId:          checker.WARN,
		checker.NewRequiredRequestParameterPropertyId: checker.WARN,
		checker.NewRequiredRequestHeaderPropertyId:    checker.WARN,
		checker.ResponseRequiredPropertyAddedId:       checker.INFO,
	}, changeLevelsById(t, "required_property_added_across_all_of_base", "required_property_added_across_all_of_revision"))
}

// Removing a request property is reported by one id, required or not.
func TestRequiredPropertyRemovedAcrossAllOf(t *testing.T) {
	require.Equal(t, map[string]checker.Level{
		checker.RequestPropertyRemovedId:          checker.WARN,
		checker.RequestParameterPropertyRemovedId: checker.WARN,
		checker.ResponseRequiredPropertyRemovedId: checker.WARN,
	}, changeLevelsById(t, "required_property_added_across_all_of_revision", "required_property_added_across_all_of_base"))
}

func TestRequiredPropertyBecameReadOnlyAcrossAllOf(t *testing.T) {
	require.Equal(t, map[string]checker.Level{
		checker.RequestRequiredPropertyBecameReadOnlyCheckId: checker.WARN,
		checker.ResponseRequiredPropertyBecameReadOnlyId:     checker.INFO,
	}, changeLevelsById(t, "required_property_read_only_across_all_of_base", "required_property_read_only_across_all_of_revision"))
}

func TestRequiredPropertyBecameNotReadOnlyAcrossAllOf(t *testing.T) {
	require.Equal(t, map[string]checker.Level{
		checker.RequestRequiredPropertyBecameNonReadOnlyCheckId: checker.WARN,
		checker.ResponseRequiredPropertyBecameNonReadOnlyId:     checker.INFO,
	}, changeLevelsById(t, "required_property_read_only_across_all_of_revision", "required_property_read_only_across_all_of_base"))
}
