package diffwalk

import (
	"github.com/getkin/kin-openapi/openapi3"

	"github.com/oasdiff/oasdiff/checker/internal/adjust"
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
	referrers func() schemawalk.Referrers
}

// NewChange returns a change to the parameter's own schema.
func (p ParamInfo) NewChange(id string, args []any, comment string) model.ApiChange {
	return p.OpInfo.NewChange(id, args, comment).WithSchema(p.ParamDiff.SchemaDiff, p.ParamDiff.SchemaDiff, "").
		WithAllOfDisclaimers(false, p.ParamDiff.SchemaDiff)
}

// AddedEnumValueAdjustments returns the facts about a value added to the enum
// of the parameter's own schema that alter how the change is judged.
func (p ParamInfo) AddedEnumValueAdjustments(value any) adjust.List {
	return addedEnumValueAdjustments(schemawalk.Property{}, p.ParamDiff.SchemaDiff, value, p.Referrers)
}

// RemovedEnumValueAdjustments is AddedEnumValueAdjustments for a value
// removed from the enum.
func (p ParamInfo) RemovedEnumValueAdjustments(value any) adjust.List {
	return removedEnumValueAdjustments(schemawalk.Property{}, p.ParamDiff.SchemaDiff, value, p.Referrers)
}

// Referrers returns the references to every schema under the parameter's
// schema (see schemawalk.Referrers).
func (p ParamInfo) Referrers() schemawalk.Referrers {
	return p.referrers()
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
	schemawalk.AddedProperties(p.ParamDiff.SchemaDiff, p.addedOrRemovedProperty(false, processor))
}

// WalkRemovedProperties invokes processor for every property removed under
// the parameter's schema.
func (p ParamInfo) WalkRemovedProperties(processor func(prop ParamAddedOrRemovedPropertyInfo)) {
	schemawalk.DeletedProperties(p.ParamDiff.SchemaDiff, p.addedOrRemovedProperty(true, processor))
}

func (p ParamInfo) addedOrRemovedProperty(removed bool, processor func(prop ParamAddedOrRemovedPropertyInfo)) func(schemawalk.Property, *openapi3.Schema) {
	return func(property schemawalk.Property, schema *openapi3.Schema) {
		processor(ParamAddedOrRemovedPropertyInfo{
			ParamInfo: p,
			Property:  property,
			Schema:    schema,
			removed:   removed,
		})
	}
}

// WalkPropertiesBecameRequired invokes processor for every property of the
// parameter's schema or of a schema under it that became required. A
// read-only property is skipped: a parameter is sent in a request, and a
// read-only property is not.
func (p ParamInfo) WalkPropertiesBecameRequired(processor func(change RequiredChange)) {
	becameRequired := func(change RequiredChange) {
		if !change.Added || change.Revision.ReadOnly {
			return
		}
		processor(change)
	}

	root := p.ParamDiff.SchemaDiff
	// the parameter's schema itself: its properties are named without a path
	reportRequiredChanges(p.OpInfo, root, schemawalk.Property{}, p.NewChange, becameRequired)
	p.WalkProperties(func(prop ParamPropertyInfo) {
		reportRequiredChanges(p.OpInfo, prop.PropertyDiff, prop.Property, prop.NewChange, func(change RequiredChange) {
			// The walk is at the schema that lists the property as required,
			// and the change is about the property, so it is recorded there.
			change.NewChange = change.NewChange.WithSchema(root, change.SchemaDiff, change.Path)
			becameRequired(change)
		})
	})
}
