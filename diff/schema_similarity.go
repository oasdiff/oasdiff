package diff

import (
	"cmp"
	"reflect"
	"slices"

	"github.com/getkin/kin-openapi/openapi3"
)

// schemaSimilarity says how close two schemas are, to tell a schema that was
// edited from one that was replaced by another.
type schemaSimilarity struct {
	typeChanged     bool // whether the two schemas have no type in common
	changedKeywords int
}

// newSchemaSimilarity returns the similarity of two schemas, given the diff
// between them.
func newSchemaSimilarity(schemaRef1, schemaRef2 *openapi3.SchemaRef, diff *SchemaDiff) schemaSimilarity {
	return schemaSimilarity{
		typeChanged:     !shareType(schemaRef1, schemaRef2),
		changedKeywords: diff.changedKeywords(),
	}
}

// compare orders the closer pair first: one that shares a type before one
// that does not, then the one with fewer changed keywords.
func (s schemaSimilarity) compare(other schemaSimilarity) int {
	if s.typeChanged != other.typeChanged {
		if other.typeChanged {
			return -1
		}
		return 1
	}
	return cmp.Compare(s.changedKeywords, other.changedKeywords)
}

// shareType reports whether the two schemas can describe the same value: one
// of them has no type, or they have a type in common. An integer is a number.
func shareType(schemaRef1, schemaRef2 *openapi3.SchemaRef) bool {
	types1, types2 := schemaValue(schemaRef1).Type.Slice(), schemaValue(schemaRef2).Type.Slice()
	if len(types1) == 0 || len(types2) == 0 {
		return true
	}
	return slices.ContainsFunc(types1, func(type1 string) bool {
		return slices.ContainsFunc(types2, func(type2 string) bool {
			return type1 == type2 || isNumeric(type1) && isNumeric(type2)
		})
	})
}

func isNumeric(schemaType string) bool {
	return schemaType == openapi3.TypeInteger || schemaType == openapi3.TypeNumber
}

// changedKeywords returns the number of keywords that differ between the two
// schemas of the diff, counting each property that was added, removed or
// modified as one.
func (diff *SchemaDiff) changedKeywords() int {
	if diff == nil {
		return 0
	}

	// the schema objects and their names are context rather than a change
	changes := *diff
	changes.Base, changes.Revision, changes.BaseComponent, changes.RevisionComponent = nil, nil, "", ""

	result := 0
	for _, field := range reflect.ValueOf(changes).Fields() {
		if !field.IsZero() {
			result++
		}
	}
	if properties := diff.PropertiesDiff; properties != nil {
		// counted once above, as a keyword
		result += len(properties.Added) + len(properties.Deleted) + len(properties.Modified) - 1
	}
	return result
}
