package checker

import (
	"github.com/getkin/kin-openapi/openapi3"
	"github.com/oasdiff/oasdiff/checker/internal/schemawalk"
	"github.com/oasdiff/oasdiff/diff"
)

// paramInfo is what walkModifiedParameters hands its processor.
type paramInfo struct {
	opInfo    opInfo
	location  string
	name      string
	paramDiff *diff.ParameterDiff
}

// newChange returns a change to the parameter's own schema.
func (p paramInfo) newChange(id string, args []any, comment string) ApiChange {
	return p.opInfo.NewApiChange(id, args, comment).WithSchema(p.paramDiff.SchemaDiff, p.paramDiff.SchemaDiff, "").
		WithAllOfDisclaimers(false, p.paramDiff.SchemaDiff)
}

// walkProperties invokes processor for every modified property under the
// parameter's schema that the schema walk reaches.
func (p paramInfo) walkProperties(processor func(prop paramPropertyInfo)) {
	schemawalk.ModifiedProperties(p.paramDiff.SchemaDiff, func(property schemawalk.Property, propertyDiff *diff.SchemaDiff) {
		// A sub-schema present on one side only has a nil Base or Revision,
		// and no property check has anything to say about it.
		if propertyDiff == nil || propertyDiff.Base == nil || propertyDiff.Revision == nil {
			return
		}
		processor(paramPropertyInfo{
			paramInfo:    p,
			Property:     property,
			propertyDiff: propertyDiff,
		})
	})
}

// walkAddedProperties invokes processor for every property added under the
// parameter's schema.
func (p paramInfo) walkAddedProperties(processor func(prop paramAddedPropertyInfo)) {
	schemawalk.AddedProperties(p.paramDiff.SchemaDiff, func(property schemawalk.Property, added *openapi3.Schema) {
		processor(paramAddedPropertyInfo{
			paramInfo: p,
			Property:  property,
			property:  added,
		})
	})
}
