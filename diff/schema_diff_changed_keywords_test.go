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
