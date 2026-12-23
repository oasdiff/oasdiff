package diff_test

import (
	"encoding/json"
	"testing"

	"github.com/oasdiff/oasdiff/diff"
	"github.com/stretchr/testify/require"
	"go.yaml.in/yaml/v3"
)

// The pattern recognitions interpret changes that the output already shows, so they are not output themselves.
func TestSchemaDiff_PatternRecognitionsAreNotOutput(t *testing.T) {
	schemaDiff := diff.SchemaDiff{
		ListOfTypesDiff:      &diff.ListOfTypesDiff{Added: []string{"integer"}},
		OneOfWrappingDiff:    &diff.OneOfWrappingDiff{NumAlternatives: 2},
		NullableWrappingDiff: &diff.NullableWrappingDiff{NullabilityAdded: true},
	}

	asJSON, err := json.Marshal(schemaDiff)
	require.NoError(t, err)
	require.JSONEq(t, "{}", string(asJSON))

	asYAML, err := yaml.Marshal(schemaDiff)
	require.NoError(t, err)
	require.YAMLEq(t, "{}", string(asYAML))
}
