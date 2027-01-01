package diffwalk

import (
	"github.com/getkin/kin-openapi/openapi3"
	"github.com/oasdiff/oasdiff/checker/internal/adjust"
	"github.com/oasdiff/oasdiff/checker/internal/model"
	"github.com/oasdiff/oasdiff/checker/internal/schemawalk"
	"github.com/oasdiff/oasdiff/checker/rules"
	"github.com/oasdiff/oasdiff/diff"
)

// SchemaInfo is the schema of a body, of a parameter or of a response header,
// which the walk of its properties starts from.
type SchemaInfo struct {
	SchemaDiff *diff.SchemaDiff
	referrers  func() schemawalk.Referrers
	direction  rules.Direction
}

func newSchemaInfo(schemaDiff *diff.SchemaDiff, direction rules.Direction) SchemaInfo {
	return SchemaInfo{
		SchemaDiff: schemaDiff,
		referrers:  schemawalk.LazyReferrers(schemaDiff),
		direction:  direction,
	}
}

// addSchemaInfo records that change is in the schema itself. The walk starts
// at this schema, so it is under no allOf branch: the disclaimer depends only
// on whether the schema has an allOf of its own.
func (s SchemaInfo) addSchemaInfo(change model.ApiChange) model.ApiChange {
	return change.WithSchema(s.SchemaDiff, s.SchemaDiff, "").WithAllOfDisclaimers(false, s.SchemaDiff)
}

// Referrers returns the references to every schema under the schema (see
// schemawalk.Referrers).
func (s SchemaInfo) Referrers() schemawalk.Referrers {
	return s.referrers()
}

// AddedEnumValueAdjustments returns the facts about a value added to the enum
// of the schema that alter how the change is judged.
func (s SchemaInfo) AddedEnumValueAdjustments(value any) adjust.List {
	return addedEnumValueAdjustments(schemawalk.Property{}, s.SchemaDiff, value, s.Referrers)
}

// RemovedEnumValueAdjustments is AddedEnumValueAdjustments for a value
// removed from the enum.
func (s SchemaInfo) RemovedEnumValueAdjustments(value any) adjust.List {
	return removedEnumValueAdjustments(schemawalk.Property{}, s.SchemaDiff, value, s.Referrers)
}

// walkProperties invokes processor for every modified property under the
// schema that the schema walk reaches.
func (s SchemaInfo) walkProperties(processor func(p PropertyInfo)) {
	schemawalk.ModifiedProperties(s.SchemaDiff, func(property schemawalk.Property, propertyDiff *diff.SchemaDiff) {
		// A single-valued sub-schema present on one side only (items removed,
		// say) has a nil Base or Revision. Every property check reads both and
		// has nothing to say about a side that does not exist.
		if propertyDiff == nil || propertyDiff.Base == nil || propertyDiff.Revision == nil {
			return
		}
		processor(PropertyInfo{Property: property, PropertyDiff: propertyDiff, root: s})
	})
}

// walkAddedProperties invokes processor for every property added under the
// schema.
func (s SchemaInfo) walkAddedProperties(processor func(p AddedOrRemovedPropertyInfo)) {
	schemawalk.AddedProperties(s.SchemaDiff, s.addedOrRemovedProperty(false, processor))
}

// walkRemovedProperties invokes processor for every property removed under
// the schema.
func (s SchemaInfo) walkRemovedProperties(processor func(p AddedOrRemovedPropertyInfo)) {
	schemawalk.DeletedProperties(s.SchemaDiff, s.addedOrRemovedProperty(true, processor))
}

func (s SchemaInfo) addedOrRemovedProperty(removed bool, processor func(p AddedOrRemovedPropertyInfo)) func(schemawalk.Property, *openapi3.Schema) {
	return func(property schemawalk.Property, schema *openapi3.Schema) {
		processor(AddedOrRemovedPropertyInfo{Property: property, Schema: schema, removed: removed, root: s})
	}
}

// walkRequiredChanges invokes processor for every property of the schema or
// of a schema under it that became required or optional. newChange returns a
// change to the schema itself.
func (s SchemaInfo) walkRequiredChanges(opInfo OpInfo, newChange NewChangeFunc, processor func(change RequiredChange)) {
	// the schema itself: its properties are named without a path
	reportRequiredChanges(opInfo, s.SchemaDiff, schemawalk.Property{}, newChange, processor)
	s.walkProperties(func(p PropertyInfo) {
		atProperty := func(id string, args []any, comment string) model.ApiChange {
			return p.addPropertyInfo(newChange(id, args, comment))
		}
		reportRequiredChanges(opInfo, p.PropertyDiff, p.Property, atProperty, func(change RequiredChange) {
			// The walk is at the schema that lists the property as required,
			// and the change is about the property, so it is recorded there.
			change.NewChange = change.NewChange.WithSchema(s.SchemaDiff, change.SchemaDiff, change.Path)
			processor(change)
		})
	})
}
