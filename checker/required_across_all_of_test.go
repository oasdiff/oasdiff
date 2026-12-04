package checker_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/oasdiff/oasdiff/checker"
	"github.com/oasdiff/oasdiff/diff"
)

// requiredChangeLevels returns the level of each change between the two
// fixtures, by id, and checks that each carries the allOf comment.
func requiredChangeLevels(t *testing.T, baseFile, revisionFile string) map[string]checker.Level {
	t.Helper()
	base, err := open("../data/checker/" + baseFile + ".yaml")
	require.NoError(t, err)
	revision, err := open("../data/checker/" + revisionFile + ".yaml")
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

// In a request body, a query parameter, a request header and a response. The
// levels are capped at warning by the allOf disclaimer.
var becameRequiredUnderAllOf = map[string]checker.Level{
	checker.RequestPropertyBecameRequiredId:          checker.WARN,
	checker.RequestParameterPropertyBecameRequiredId: checker.WARN,
	checker.RequestHeaderPropertyBecameRequiredId:    checker.WARN,
	checker.ResponsePropertyBecameRequiredId:         checker.INFO,
}

// There is no check for a parameter or header property that became optional.
var becameOptionalUnderAllOf = map[string]checker.Level{
	checker.RequestPropertyBecameOptionalId:  checker.INFO,
	checker.ResponsePropertyBecameOptionalId: checker.WARN,
}

// The places a required list and the property it names can be in one object.
var requiredAndDeclaredApart = map[string]string{
	"the schema requires what its allOf branch declares":   "required_across_all_of",
	"an allOf branch requires what another one declares":   "required_in_all_of_branch",
	"an allOf branch requires what its schema declares":    "required_in_all_of_branch_of_declaring_schema",
	"a required list beside a $ref, which OpenAPI 3.1 has": "required_beside_ref",
}

func TestPropertyBecameRequiredAcrossAllOf(t *testing.T) {
	for name, fixture := range requiredAndDeclaredApart {
		t.Run(name, func(t *testing.T) {
			require.Equal(t, becameRequiredUnderAllOf, requiredChangeLevels(t, fixture+"_base", fixture+"_revision"))
		})
	}
}

func TestPropertyBecameOptionalAcrossAllOf(t *testing.T) {
	for name, fixture := range requiredAndDeclaredApart {
		t.Run(name, func(t *testing.T) {
			require.Equal(t, becameOptionalUnderAllOf, requiredChangeLevels(t, fixture+"_revision", fixture+"_base"))
		})
	}
}

// One allOf branch stops requiring a property that another branch still
// requires, or starts requiring it as well, so the object requires it on
// both sides.
func TestRequirementKeptByAllOfSibling(t *testing.T) {
	require.Empty(t, requiredChangeLevels(t, "required_kept_by_all_of_sibling_base", "required_kept_by_all_of_sibling_revision"))
	require.Empty(t, requiredChangeLevels(t, "required_kept_by_all_of_sibling_revision", "required_kept_by_all_of_sibling_base"))
}
