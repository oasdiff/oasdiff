package checker

import (
	"github.com/oasdiff/oasdiff/checker/internal/schemawalk"
	"github.com/oasdiff/oasdiff/diff"
)

// AllOfSchemaChanged reports whether a schema that has an allOf changed in a
// request body, a response body, a parameter or a response header.
//
// The checks compare the branches of an allOf one at a time, so a change
// that depends on two of them, such as a property declared in one branch and
// required by another, can go unreported. A caller that did not flatten the
// allOf can use this to say so.
func AllOfSchemaChanged(diffReport *diff.Diff, operationsSources diff.OperationsSourcesMap, config *Config) bool {
	if diffReport == nil || diffReport.PathsDiff == nil {
		return false
	}

	found := false
	visit := func(schemaDiff *diff.SchemaDiff) {
		if found || schemaDiff == nil {
			return
		}
		found = hasAllOf(schemaDiff)
		schemawalk.ModifiedProperties(schemaDiff, func(_ schemawalk.Property, propertyDiff *diff.SchemaDiff) {
			found = found || hasAllOf(propertyDiff)
		})
	}

	walkModifiedRequestBodySchemas(diffReport, operationsSources, config, func(info mediaTypeInfo) {
		visit(info.schemaDiff)
	})
	walkModifiedResponseSchemas(diffReport, operationsSources, config, func(info mediaTypeInfo) {
		visit(info.schemaDiff)
	})
	walkModifiedParameters(diffReport, operationsSources, config, func(p paramInfo) {
		visit(p.paramDiff.SchemaDiff)
	})
	walkModifiedResponseHeaders(diffReport, operationsSources, config, func(h headerInfo) {
		visit(h.headerDiff.SchemaDiff)
	})
	return found
}

func hasAllOf(schemaDiff *diff.SchemaDiff) bool {
	return schemaDiff != nil && (schemaHasAllOf(schemaDiff.Base) || schemaHasAllOf(schemaDiff.Revision))
}
