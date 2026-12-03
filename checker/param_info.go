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
func (p paramInfo) walkAddedProperties(processor func(prop paramAddedOrRemovedPropertyInfo)) {
	schemawalk.AddedProperties(p.paramDiff.SchemaDiff, p.addedOrRemovedProperty(processor))
}

// walkRemovedProperties invokes processor for every property removed under
// the parameter's schema.
func (p paramInfo) walkRemovedProperties(processor func(prop paramAddedOrRemovedPropertyInfo)) {
	schemawalk.DeletedProperties(p.paramDiff.SchemaDiff, p.addedOrRemovedProperty(processor))
}

func (p paramInfo) addedOrRemovedProperty(processor func(prop paramAddedOrRemovedPropertyInfo)) func(schemawalk.Property, *openapi3.Schema) {
	return func(property schemawalk.Property, schema *openapi3.Schema) {
		processor(paramAddedOrRemovedPropertyInfo{
			paramInfo: p,
			Property:  property,
			property:  schema,
		})
	}
}

// walkPropertiesBecameRequired invokes processor for every property of the
// parameter's schema or of a schema under it that became required. A
// read-only property is skipped: a parameter is sent in a request, and a
// read-only property is not.
func (p paramInfo) walkPropertiesBecameRequired(operationsSources diff.OperationsSourcesMap, processor func(change requiredChange)) {
	becameRequired := func(change requiredChange) {
		if !change.added || change.property.readOnly {
			return
		}
		processor(change)
	}

	root := p.paramDiff.SchemaDiff
	// the parameter's schema itself: its properties are named without a path
	reportRequiredChanges(operationsSources, p.opInfo.operations, root, schemawalk.Property{}, p.newChange, becameRequired)
	p.walkProperties(func(prop paramPropertyInfo) {
		reportRequiredChanges(operationsSources, p.opInfo.operations, prop.propertyDiff, prop.Property, prop.newChange, func(change requiredChange) {
			// The walk is at the schema that lists the property as required,
			// and the change is about the property, so it is recorded there.
			change.newChange = change.newChange.withSchema(root, change.schemaDiff, change.path)
			becameRequired(change)
		})
	})
}
