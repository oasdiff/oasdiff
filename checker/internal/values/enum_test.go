package values_test

import (
	"testing"

	"github.com/oasdiff/oasdiff/checker/internal/values"
	"github.com/oasdiff/oasdiff/diff"
	"github.com/stretchr/testify/require"
)

// A schema whose enum did not change has no enum values added or removed.
func TestEnumValues_NoEnumChange(t *testing.T) {
	require.Nil(t, values.DeletedEnumValues(&diff.SchemaDiff{}))
	require.Nil(t, values.AddedEnumValues(&diff.SchemaDiff{}))
}
