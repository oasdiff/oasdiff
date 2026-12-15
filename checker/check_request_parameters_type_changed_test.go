package checker_test

import (
	"testing"

	"github.com/oasdiff/oasdiff/checker"
	"github.com/oasdiff/oasdiff/diff"
	"github.com/stretchr/testify/require"
)

// under OpenAPI 3.1, widening a nullable scalar query parameter to a
// nullable form/explode array of the same scalar is still backwards-compatible
// (#918). "null" is stripped from both sides before the scalar-to-array check,
// so preserving or adding nullability does not turn a safe widening into a
// breaking change.
func TestRequestQueryParamScalarToFormExplodeArray_31Nullable(t *testing.T) {
	for _, tc := range []struct {
		name     string
		base     string
		revision string
	}{
		// scalar string -> [array, null] (null added on the array side)
		{"scalar to nullable array", "request_param_scalar_to_array_31_base.yaml", "request_param_scalar_to_array_31_revision.yaml"},
		// [string, null] -> [array, null], nullable items (nullable on both sides)
		{"nullable scalar to nullable array", "request_param_nullable_to_array_31_base.yaml", "request_param_nullable_to_array_31_revision.yaml"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s1, err := open("../data/checker/" + tc.base)
			require.NoError(t, err)
			s2, err := open("../data/checker/" + tc.revision)
			require.NoError(t, err)

			d, osm, err := diff.GetWithOperationsSourcesMap(diff.NewConfig(), s1, s2)
			require.NoError(t, err)
			errs := checker.CheckBackwardCompatibilityUntilLevel(singleCheckConfig(checker.RequestParameterTypeChangedCheck), d, osm, checker.INFO)
			require.Len(t, errs, 1)
			require.Equal(t, checker.RequestParameterTypeGeneralizedId, errs[0].GetId(),
				"nullable scalar->form/explode array widening must be a generalization, not breaking")
			require.Equal(t, checker.INFO, errs[0].GetLevel())
		})
	}
}
