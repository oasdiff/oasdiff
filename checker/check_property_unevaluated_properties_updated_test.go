package checker_test

import (
	"testing"

	"github.com/oasdiff/oasdiff/checker"
	"github.com/oasdiff/oasdiff/diff"
	"github.com/stretchr/testify/require"
)

func unevaluatedPropertiesChanges(t *testing.T, base, revision string) checker.Changes {
	t.Helper()
	s1, err := open("../data/checker/unevaluated_properties_" + base + ".yaml")
	require.NoError(t, err)
	s2, err := open("../data/checker/unevaluated_properties_" + revision + ".yaml")
	require.NoError(t, err)
	d, osm, err := diff.GetWithOperationsSourcesMap(diff.NewConfig(), s1, s2)
	require.NoError(t, err)
	errs := checker.CheckBackwardCompatibilityUntilLevel(allChecksConfig(), d, osm, checker.INFO)
	result := checker.Changes{}
	for _, e := range errs {
		switch e.GetId() {
		case checker.RequestBodyUnevaluatedPropertiesNarrowedId, checker.RequestBodyUnevaluatedPropertiesWidenedId,
			checker.RequestPropertyUnevaluatedPropertiesNarrowedId, checker.RequestPropertyUnevaluatedPropertiesWidenedId,
			checker.ResponseBodyUnevaluatedPropertiesNarrowedId, checker.ResponseBodyUnevaluatedPropertiesWidenedId,
			checker.ResponsePropertyUnevaluatedPropertiesNarrowedId, checker.ResponsePropertyUnevaluatedPropertiesWidenedId,
			checker.RequestBodyUnevaluatedPropertiesAddedId, checker.RequestBodyUnevaluatedPropertiesRemovedId,
			checker.RequestPropertyUnevaluatedPropertiesAddedId, checker.RequestPropertyUnevaluatedPropertiesRemovedId,
			checker.ResponseBodyUnevaluatedPropertiesAddedId, checker.ResponseBodyUnevaluatedPropertiesRemovedId,
			checker.ResponsePropertyUnevaluatedPropertiesAddedId, checker.ResponsePropertyUnevaluatedPropertiesRemovedId:
			result = append(result, e)
		}
	}
	return result
}

// a subschema appearing or disappearing on an open object keeps the
// unevaluated-properties-added/removed rules
func TestUnevaluatedPropertiesSubschemaAgainstOpen(t *testing.T) {
	require.Equal(t, map[string]checker.Level{
		checker.RequestPropertyUnevaluatedPropertiesRemovedId:  checker.INFO,
		checker.ResponsePropertyUnevaluatedPropertiesRemovedId: checker.ERR,
	}, changeSummary(unevaluatedPropertiesChanges(t, "base", "true")))
	require.Equal(t, map[string]checker.Level{
		checker.RequestPropertyUnevaluatedPropertiesAddedId:  checker.ERR,
		checker.ResponsePropertyUnevaluatedPropertiesAddedId: checker.INFO,
	}, changeSummary(unevaluatedPropertiesChanges(t, "true", "base")))
}

func changeSummary(changes checker.Changes) map[string]checker.Level {
	result := map[string]checker.Level{}
	for _, c := range changes {
		result[c.GetId()] = c.GetLevel()
	}
	return result
}
