package checker

import (
	"github.com/getkin/kin-openapi/openapi3"

	"github.com/oasdiff/oasdiff/checker/internal/location"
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

// walkPropertiesBecameRequired invokes processor for every property that was
// in the parameter's schema and became required in it. newChange returns a
// change recorded at that property.
func (p paramInfo) walkPropertiesBecameRequired(operationsSources diff.OperationsSourcesMap, processor func(propertyPath string, newChange func(id string, args []any) ApiChange)) {
	if p.paramDiff.SchemaDiff == nil {
		return
	}

	if p.paramDiff.SchemaDiff.RequiredDiff != nil {
		for _, changedRequiredPropertyName := range p.paramDiff.SchemaDiff.RequiredDiff.Added {
			if p.paramDiff.SchemaDiff.Revision.Properties[changedRequiredPropertyName] == nil {
				continue
			}
			if p.paramDiff.SchemaDiff.Revision.Properties[changedRequiredPropertyName].Value.ReadOnly {
				continue
			}

			if p.paramDiff.SchemaDiff.Base.Properties[changedRequiredPropertyName] == nil {
				// A new required property is reported as added, not as became required.
				continue
			}

			baseSource, revisionSource := location.SchemaAddedItemSources(operationsSources, p.opInfo.operations, p.paramDiff.SchemaDiff, "required", changedRequiredPropertyName)
			processor(changedRequiredPropertyName, func(id string, args []any) ApiChange {
				return p.newChange(id, args, "").WithSources(baseSource, revisionSource)
			})
		}
	}

	p.walkProperties(func(prop paramPropertyInfo) {
		requiredDiff := prop.propertyDiff.RequiredDiff
		if requiredDiff == nil {
			return
		}
		for _, changedRequiredPropertyName := range requiredDiff.Added {
			if prop.propertyDiff.Revision.Properties[changedRequiredPropertyName] == nil {
				continue
			}
			if prop.propertyDiff.Revision.Properties[changedRequiredPropertyName].Value.ReadOnly {
				continue
			}
			propBaseSource, propRevisionSource := location.SchemaAddedItemSources(operationsSources, p.opInfo.operations, prop.propertyDiff, "required", changedRequiredPropertyName)
			// The walk is at the schema that lists the property as required,
			// and the change is about the property, so it is recorded there.
			changedPropertyPath := prop.ChildName(changedRequiredPropertyName)
			processor(changedPropertyPath, func(id string, args []any) ApiChange {
				return prop.newChange(id, args, "").
					WithSchema(p.paramDiff.SchemaDiff, prop.propertyDiff, changedPropertyPath).WithSources(propBaseSource, propRevisionSource)
			})
		}
	})
}
