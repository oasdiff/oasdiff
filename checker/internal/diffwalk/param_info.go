package diffwalk

import (
	"github.com/getkin/kin-openapi/openapi3"

	"github.com/oasdiff/oasdiff/checker/internal/model"
	"github.com/oasdiff/oasdiff/checker/internal/schemawalk"
	"github.com/oasdiff/oasdiff/diff"
)

// ParamInfo is what WalkModifiedParameters hands its processor.
type ParamInfo struct {
	OpInfo    OpInfo
	Location  string
	ParamName string
	ParamDiff *diff.ParameterDiff
}

// NewChange returns a change to the parameter's own schema.
func (p ParamInfo) NewChange(id string, args []any, comment string) model.ApiChange {
	return p.OpInfo.NewApiChange(id, args, comment).WithSchema(p.ParamDiff.SchemaDiff, p.ParamDiff.SchemaDiff, "").
		WithAllOfDisclaimers(false, p.ParamDiff.SchemaDiff)
}

// WalkProperties invokes processor for every modified property under the
// parameter's schema that the schema walk reaches.
func (p ParamInfo) WalkProperties(processor func(prop ParamPropertyInfo)) {
	schemawalk.ModifiedProperties(p.ParamDiff.SchemaDiff, func(property schemawalk.Property, propertyDiff *diff.SchemaDiff) {
		// A sub-schema present on one side only has a nil Base or Revision,
		// and no property check has anything to say about it.
		if propertyDiff == nil || propertyDiff.Base == nil || propertyDiff.Revision == nil {
			return
		}
		processor(ParamPropertyInfo{
			ParamInfo:    p,
			Property:     property,
			PropertyDiff: propertyDiff,
		})
	})
}

// WalkAddedProperties invokes processor for every property added under the
// parameter's schema.
func (p ParamInfo) WalkAddedProperties(processor func(prop ParamAddedOrRemovedPropertyInfo)) {
	schemawalk.AddedProperties(p.ParamDiff.SchemaDiff, p.addedOrRemovedProperty(processor))
}

// WalkRemovedProperties invokes processor for every property removed under
// the parameter's schema.
func (p ParamInfo) WalkRemovedProperties(processor func(prop ParamAddedOrRemovedPropertyInfo)) {
	schemawalk.DeletedProperties(p.ParamDiff.SchemaDiff, p.addedOrRemovedProperty(processor))
}

func (p ParamInfo) addedOrRemovedProperty(processor func(prop ParamAddedOrRemovedPropertyInfo)) func(schemawalk.Property, *openapi3.Schema) {
	return func(property schemawalk.Property, schema *openapi3.Schema) {
		processor(ParamAddedOrRemovedPropertyInfo{
			ParamInfo: p,
			Property:  property,
			Schema:    schema,
		})
	}
}
