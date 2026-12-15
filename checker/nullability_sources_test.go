package checker_test

import (
	"testing"

	"github.com/oasdiff/oasdiff/checker"
	"github.com/oasdiff/oasdiff/diff"
	"github.com/stretchr/testify/require"
)

// When the composition's nullability moved without any one branch changing
// its own, the oneOf itself is located.
func TestNullabilitySources_ComposedWithoutChangedBranch(t *testing.T) {
	s1, s2 := oneOfNullBranchSpecs(t)
	// Both sides get the nullable branch, and the base's first branch is an
	// enum where the revision's is null: the revision has a second branch
	// accepting null, but no branch that was typed and gained "null".
	for _, schema := range addressSchemas(s1) {
		schema.OneOf[1] = addressSchemas(s2)[0].OneOf[1]
		schema.OneOf[0].Value.Type = nil
		schema.OneOf[0].Value.Enum = []any{"none"}
	}

	d, osm, err := diff.GetWithOperationsSourcesMap(diff.NewConfig(), s1, s2)
	require.NoError(t, err)
	changes := checker.CheckBackwardCompatibilityUntilLevel(singleCheckConfig(checker.RequestPropertyBecameNotNullableCheck), d, osm, checker.INFO)
	require.Len(t, changes, 1)
	apiChange := changes[0].(checker.ApiChange)
	require.Equal(t, 17, apiChange.BaseSource.Line)
	require.Equal(t, 17, apiChange.RevisionSource.Line)
}
