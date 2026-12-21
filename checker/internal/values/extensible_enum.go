package values

import (
	"github.com/getkin/kin-openapi/openapi3"
	"github.com/oasdiff/oasdiff/checker/internal/extension"
	"github.com/oasdiff/oasdiff/diff"
	"github.com/oasdiff/oasdiff/utils"
)

// AddedExtensibleEnumValues returns the values added to the x-extensible-enum
// of a schema, as they are written in the spec. It returns none unless the
// extension is a list in the base and in the revision.
func AddedExtensibleEnumValues(schemaDiff *diff.SchemaDiff) []string {
	base, revision := extensibleEnumChange(schemaDiff)
	return revision.Minus(base).ToStringList()
}

// DeletedExtensibleEnumValues is AddedExtensibleEnumValues for the values
// removed.
func DeletedExtensibleEnumValues(schemaDiff *diff.SchemaDiff) []string {
	base, revision := extensibleEnumChange(schemaDiff)
	return base.Minus(revision).ToStringList()
}

// extensibleEnumChange returns the values of an x-extensible-enum that
// changed, in the base and in the revision.
func extensibleEnumChange(schemaDiff *diff.SchemaDiff) (base, revision utils.StringSet) {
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
func extensibleEnumValues(schema *openapi3.Schema) (utils.StringSet, bool) {
	list, ok := schema.Extensions[diff.XExtensibleEnumExtension].([]any)
	if !ok {
		return nil, false
	}
	values := make(utils.StringSet, len(list))
	for _, value := range list {
		values.Add(extension.ValueText(value))
	}
	return values, true
}
