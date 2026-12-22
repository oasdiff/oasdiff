package values_test

import (
	"testing"

	"github.com/oasdiff/oasdiff/checker/internal/schemawalk"
	"github.com/oasdiff/oasdiff/checker/internal/values"
	"github.com/oasdiff/oasdiff/diff"
	"github.com/stretchr/testify/require"
)

// A schema that is inside no union, such as the schema of a body or of a
// parameter, has no anyOf branch to accept the value.
func TestOpenUnion_SchemaInsideNoUnion(t *testing.T) {
	schemaDiff := &diff.SchemaDiff{}
	noReferrers := func() schemawalk.Referrers { return schemawalk.Referrers{} }

	require.False(t, values.OpenUnionAccepted(schemawalk.Property{}, schemaDiff, "bird", noReferrers))
	require.False(t, values.OpenUnionStillAccepts(schemawalk.Property{}, schemaDiff, "bird", noReferrers))
}
