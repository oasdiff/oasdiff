package checker_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/oasdiff/oasdiff/checker"
	"github.com/oasdiff/oasdiff/diff"
)

// requiredAcrossAllOf returns the level of each change between the two
// fixtures, by id, and checks that each carries the allOf comment.
func requiredAcrossAllOf(t *testing.T, baseFile, revisionFile string) map[string]checker.Level {
	t.Helper()
	base, err := open("../data/checker/required_across_all_of_" + baseFile + ".yaml")
	require.NoError(t, err)
	revision, err := open("../data/checker/required_across_all_of_" + revisionFile + ".yaml")
	require.NoError(t, err)
	d, sources, err := diff.GetWithOperationsSourcesMap(diff.NewConfig(), base, revision)
	require.NoError(t, err)

	result := map[string]checker.Level{}
	for _, change := range checker.CheckBackwardCompatibilityUntilLevel(allChecksConfig(), d, sources, checker.INFO) {
		require.NotContains(t, result, change.GetId())
		require.Equal(t, []checker.Disclaimer{checker.DisclaimerAllOfNotFlattened}, change.GetDisclaimers(), change.GetId())
		result[change.GetId()] = change.GetLevel()
	}
	return result
}

// The property is declared in an allOf branch and the parent's required list
// names it, in a request body, a query parameter, a request header and a
// response. The levels are capped at warning by the allOf disclaimer.
func TestPropertyBecameRequiredAcrossAllOf(t *testing.T) {
	require.Equal(t, map[string]checker.Level{
		checker.RequestPropertyBecameRequiredId:          checker.WARN,
		checker.RequestParameterPropertyBecameRequiredId: checker.WARN,
		checker.RequestHeaderPropertyBecameRequiredId:    checker.WARN,
		checker.ResponsePropertyBecameRequiredId:         checker.INFO,
	}, requiredAcrossAllOf(t, "base", "revision"))
}

// There is no check for a parameter or header property that became optional.
func TestPropertyBecameOptionalAcrossAllOf(t *testing.T) {
	require.Equal(t, map[string]checker.Level{
		checker.RequestPropertyBecameOptionalId:  checker.INFO,
		checker.ResponsePropertyBecameOptionalId: checker.WARN,
	}, requiredAcrossAllOf(t, "revision", "base"))
}
