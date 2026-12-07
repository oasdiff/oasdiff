package checker_test

import (
	"fmt"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/oasdiff/oasdiff/checker"
	"github.com/oasdiff/oasdiff/diff"
)

// parameterPropertyChanges returns the id and level of each change in the
// fixture, keyed by "<parameter>/<property>".
func parameterPropertyChanges(t *testing.T) map[string]string {
	t.Helper()
	base, err := open("../data/checker/request_parameter_property_updated_base.yaml")
	require.NoError(t, err)
	revision, err := open("../data/checker/request_parameter_property_updated_revision.yaml")
	require.NoError(t, err)
	d, sources, err := diff.GetWithOperationsSourcesMap(diff.NewConfig(), base, revision)
	require.NoError(t, err)

	result := map[string]string{}
	for _, change := range checker.CheckBackwardCompatibilityUntilLevel(allChecksConfig(), d, sources, checker.INFO) {
		args := change.(checker.ApiChange).Args
		// The header checks name the header first.
		parameter, property := args[0], args[1]
		if len(args) == 3 {
			parameter, property = args[2], args[0]
		}
		key := fmt.Sprintf("%v/%v", parameter, property)
		require.NotContains(t, result, key)
		result[key] = fmt.Sprintf("%s %s", change.GetId(), change.GetLevel())
	}
	return result
}

func TestRequestParameterPropertyUpdated(t *testing.T) {
	require.Equal(t, map[string]string{
		"filter/color":       checker.RequestParameterPropertyRemovedId + " warning",
		"filter/owner/email": checker.RequestParameterPropertyRemovedId + " warning",
		"filter/species":     checker.NewRequiredRequestParameterPropertyId + " error",
		"filter/age":         checker.NewOptionalRequestParameterPropertyId + " info",
		"filter/name":        checker.RequestParameterPropertyBecameRequiredId + " error",
		"filter/owner/id":    checker.RequestParameterPropertyBecameRequiredId + " error",

		// A header keeps its own ids for a required property.
		"X-Options/level":  checker.RequestParameterPropertyRemovedId + " warning",
		"X-Options/trace":  checker.NewOptionalRequestParameterPropertyId + " info",
		"X-Options/strict": checker.NewRequiredRequestHeaderPropertyId + " error",
		"X-Options/mode":   checker.RequestHeaderPropertyBecameRequiredId + " error",
	}, parameterPropertyChanges(t))
}
