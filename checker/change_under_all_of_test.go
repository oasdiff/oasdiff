package checker_test

import (
	"testing"

	"github.com/oasdiff/oasdiff/checker"
	"github.com/oasdiff/oasdiff/diff"
	"github.com/stretchr/testify/require"
)

// A change under an allOf branch, or to a schema that has an allOf, is lowered
// to a warning with the all-of-not-flattened disclaimer, whether it is in a
// body, a parameter or a header.
func TestChangeUnderAllOf(t *testing.T) {
	s1, err := open("../data/checker/change_under_all_of_base.yaml")
	require.NoError(t, err)
	s2, err := open("../data/checker/change_under_all_of_revision.yaml")
	require.NoError(t, err)

	d, osm, err := diff.GetWithOperationsSourcesMap(diff.NewConfig(), s1, s2)
	require.NoError(t, err)
	changes := checker.CheckBackwardCompatibilityUntilLevel(allChecksConfig(), d, osm, checker.INFO)

	for _, id := range []string{
		checker.RequestParameterPropertyTypeSpecializedId,
		checker.RequestParameterPropertyEnumValueRemovedId,
		checker.RequestHeaderPropertyBecameRequiredId,
		checker.RequestPropertyBecameRequiredId,
		checker.RequestParameterMaxDecreasedId,
		checker.ResponseHeaderTypeChangedId,
		"request-parameter-max-properties-decreased",
		"response-header-max-length-increased",
	} {
		change := findChange(changes, id)
		require.NotNil(t, change, id)
		require.Equal(t, checker.WARN, change.GetLevel(), id)
		require.Contains(t, change.GetDisclaimers(), checker.DisclaimerAllOfNotFlattened, id)
	}
}
