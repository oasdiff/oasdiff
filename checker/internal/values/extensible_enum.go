package values

import (
	"slices"

	"github.com/getkin/kin-openapi/openapi3"
	"github.com/oasdiff/oasdiff/checker/internal/extension"
	"github.com/oasdiff/oasdiff/diff"
)

// AddedExtensibleEnumValues returns the values added to the x-extensible-enum
// of a schema, as they are written in the spec. It returns none unless the
// extension is a list in the base and in the revision.
func AddedExtensibleEnumValues(schemaDiff *diff.SchemaDiff) []string {
	base, revision := extensibleEnumChange(schemaDiff)
	return without(revision, base)
}

// DeletedExtensibleEnumValues is AddedExtensibleEnumValues for the values
// removed.
func DeletedExtensibleEnumValues(schemaDiff *diff.SchemaDiff) []string {
	base, revision := extensibleEnumChange(schemaDiff)
	return without(base, revision)
}

// extensibleEnumChange returns the values of an x-extensible-enum that
// changed, in the base and in the revision.
func extensibleEnumChange(schemaDiff *diff.SchemaDiff) (base, revision []string) {
	if schemaDiff == nil || schemaDiff.ExtensionsDiff == nil || schemaDiff.ExtensionsDiff.Modified[diff.XExtensibleEnumExtension] == nil {
		return nil, nil
	}
	base, ok := extensibleEnumValues(schemaDiff.Base)
	if !ok {
		return nil, nil
	}
	revision, ok = extensibleEnumValues(schemaDiff.Revision)
	if !ok {
		return nil, nil
	}
	return base, revision
}

// extensibleEnumValues returns the values of the x-extensible-enum of schema,
// and false when the extension is not a list.
func extensibleEnumValues(schema *openapi3.Schema) ([]string, bool) {
	list, ok := schema.Extensions[diff.XExtensibleEnumExtension].([]any)
	if !ok {
		return nil, false
	}
	values := make([]string, len(list))
	for i, value := range list {
		values[i] = extension.ValueText(value)
	}
	return values, true
}

// without returns the members of values that are not in other.
func without(values, other []string) []string {
	return slices.DeleteFunc(slices.Clone(values), func(value string) bool {
		return slices.Contains(other, value)
	})
}
