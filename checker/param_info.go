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
// parameter's schema that schemawalk.Walker reaches.
func (p paramInfo) walkProperties(processor func(prop paramPropertyInfo)) {
	if p.paramDiff.SchemaDiff == nil {
		return
	}
	schemawalk.Walker{Enter: func(propertyPath, propertyName string, propertyDiff, parent *diff.SchemaDiff, underAllOf bool) {
		processor(paramPropertyInfo{
			paramInfo: p,
			propertyLocation: propertyLocation{
				propertyPath: propertyPath,
				propertyName: propertyName,
				underAllOf:   underAllOf,
				parent:       parent,
			},
			propertyDiff: propertyDiff,
		})
	}}.Walk(p.paramDiff.SchemaDiff)
}

// walkAddedProperties invokes processor for every property added under the
// parameter's schema.
func (p paramInfo) walkAddedProperties(processor func(prop paramAddedPropertyInfo)) {
	schemawalk.AddedProperties(p.paramDiff.SchemaDiff, func(propertyPath string, propertyName string, property *openapi3.Schema, parent *diff.SchemaDiff, underAllOf bool) {
		processor(paramAddedPropertyInfo{
			paramInfo: p,
			propertyLocation: propertyLocation{
				propertyPath: propertyPath,
				propertyName: propertyName,
				underAllOf:   underAllOf,
				parent:       parent,
			},
			property: property,
		})
	})
}
