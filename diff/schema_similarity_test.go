package diff

import (
	"testing"

	"github.com/getkin/kin-openapi/openapi3"
	"github.com/stretchr/testify/require"
)

func TestSchemaDiff_ChangedKeywords(t *testing.T) {
	var none *SchemaDiff
	require.Equal(t, 0, none.changedKeywords())

	// the schemas compared are not a change
	require.Equal(t, 0, (&SchemaDiff{Base: &openapi3.Schema{}, Revision: &openapi3.Schema{}, BaseComponent: "a", RevisionComponent: "b"}).changedKeywords())

	require.Equal(t, 2, (&SchemaDiff{
		Base:          &openapi3.Schema{},
		Revision:      &openapi3.Schema{},
		MaxLengthDiff: &ValueDiff{From: 10, To: 5},
		PatternDiff:   &ValueDiff{From: "a", To: "b"},
	}).changedKeywords())

	// each property counts, and the properties keyword does not count again
	require.Equal(t, 4, (&SchemaDiff{
		TypeDiff: &StringsDiff{Added: []string{"string"}},
		PropertiesDiff: &SchemasDiff{
			Added:    []string{"a"},
			Deleted:  []string{"b"},
			Modified: ModifiedSchemasMap{"c": &SchemaDiff{}},
		},
	}).changedKeywords())
}

func TestSchemaSimilarity_Compare(t *testing.T) {
	sameType := schemaSimilarity{changedKeywords: 5}
	otherType := schemaSimilarity{typeChanged: true, changedKeywords: 1}
	require.Negative(t, sameType.compare(otherType))
	require.Positive(t, otherType.compare(sameType))
	require.Negative(t, schemaSimilarity{changedKeywords: 1}.compare(sameType))
	require.Zero(t, sameType.compare(sameType))
}

func TestShareType(t *testing.T) {
	ref := func(types ...string) *openapi3.SchemaRef {
		return &openapi3.SchemaRef{Value: &openapi3.Schema{Type: (*openapi3.Types)(&types)}}
	}
	untyped := &openapi3.SchemaRef{Value: &openapi3.Schema{}}

	require.True(t, shareType(ref("string"), ref("string", "null")))
	require.True(t, shareType(ref("integer"), ref("number")))
	require.True(t, shareType(untyped, ref("object")))
	require.False(t, shareType(ref("string"), ref("integer")))
}
