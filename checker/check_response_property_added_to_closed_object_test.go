package checker_test

import (
	"testing"

	"github.com/getkin/kin-openapi/openapi3"
	"github.com/oasdiff/oasdiff/checker"
	"github.com/oasdiff/oasdiff/diff"
	"github.com/oasdiff/oasdiff/load"
	"github.com/stretchr/testify/require"
)

func closedObjectAllChanges(t *testing.T, base, revision string, options ...load.Option) checker.Changes {
	t.Helper()
	s1, err := load.NewSpecInfo(openapi3.NewLoader(), load.NewSource("../data/checker/closed_object_"+base+".yaml"), options...)
	require.NoError(t, err)
	s2, err := load.NewSpecInfo(openapi3.NewLoader(), load.NewSource("../data/checker/closed_object_"+revision+".yaml"), options...)
	require.NoError(t, err)
	d, osm, err := diff.GetWithOperationsSourcesMap(diff.NewConfig(), s1, s2)
	require.NoError(t, err)
	return checker.CheckBackwardCompatibilityUntilLevel(allChecksConfig(), d, osm, checker.INFO)
}

// required and optional additions to closed objects are reported once at any
// depth as errors, without duplicate info entries; the open object is still
// reported as an optional property addition
func TestResponsePropertyAddedToClosedObject(t *testing.T) {
	errs := closedObjectAllChanges(t, "base", "revision")

	type summary struct {
		id    string
		prop  any
		level checker.Level
	}
	got := make([]summary, 0, len(errs))
	for _, e := range errs {
		apiChange, ok := e.(checker.ApiChange)
		require.True(t, ok)
		got = append(got, summary{
			id:    e.GetId(),
			prop:  apiChange.Args[0],
			level: e.GetLevel(),
		})
		if e.GetId() == checker.ResponsePropertyAddedWithAdditionalPropertiesFalseId {
			require.Contains(t, e.GetUncolorizedText(checker.NewDefaultLocalizer()), "which had `additionalProperties: false`")
		}
	}
	require.ElementsMatch(t, []summary{
		{id: checker.ResponsePropertyAddedWithAdditionalPropertiesFalseId, prop: "b", level: checker.ERR},
		{id: checker.ResponsePropertyAddedWithAdditionalPropertiesFalseId, prop: "closed/y", level: checker.ERR},
		{id: checker.ResponseOptionalPropertyAddedId, prop: "open/y", level: checker.INFO},
	}, got)
}

// additionalProperties does not apply to a name that patternProperties
// matches, so a property with such a name was admitted before and its
// addition is the usual info; one that no pattern matches is the error
func TestResponsePropertyAddedToClosedObject_PatternProperties(t *testing.T) {
	errs := closedObjectAllChanges(t, "pattern_base", "pattern_revision")

	levels := map[string]checker.Level{}
	ids := map[string]string{}
	for _, e := range errs {
		name := e.(checker.ApiChange).Args[0].(string)
		levels[name], ids[name] = e.GetLevel(), e.GetId()
	}

	require.Equal(t, map[string]string{
		"x-trace": checker.ResponseOptionalPropertyAddedId,
		"b":       checker.ResponsePropertyAddedWithAdditionalPropertiesFalseId,
	}, ids)
	require.Equal(t, map[string]checker.Level{"x-trace": checker.INFO, "b": checker.ERR}, levels)
}

// removing a property from a closed response object is handled by the removal checks
func TestResponsePropertyRemovedFromClosedObject(t *testing.T) {
	for _, e := range closedObjectAllChanges(t, "revision", "base") {
		require.NotEqual(t, checker.ResponsePropertyAddedWithAdditionalPropertiesFalseId, e.GetId())
	}
}
