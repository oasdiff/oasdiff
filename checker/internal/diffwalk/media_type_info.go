package diffwalk

import (
	"github.com/getkin/kin-openapi/openapi3"
	"github.com/oasdiff/oasdiff/checker/internal/adjust"
	"github.com/oasdiff/oasdiff/checker/internal/model"
	"github.com/oasdiff/oasdiff/checker/internal/schemawalk"
	"github.com/oasdiff/oasdiff/checker/rules"
	"github.com/oasdiff/oasdiff/diff"
)

// MediaTypeInfo is what WalkModifiedRequestBodySchemas and WalkModifiedResponseSchemas
// hand their processors.
//
// ResponseStatus is empty for request bodies and carries the status code for
// responses.
type MediaTypeInfo struct {
	OpInfo           OpInfo
	referrers        func() schemawalk.Referrers
	direction        rules.Direction
	ResponseStatus   string
	MediaType        string
	includeMediaType bool
	itemSchema       bool
	SchemaDiff       *diff.SchemaDiff
}

// NewChange returns a model.ApiChange with info's plumbing pre-filled, for the
// caller to decorate further.
//
// It does not append ResponseStatus to args, though response checks generally
// pass it: each check ID's args shape is fixed at the localization layer, so
// the check owns that decision.
func (info MediaTypeInfo) NewChange(id string, args []any, comment string) model.ApiChange {
	change := info.OpInfo.NewChange(id, args, comment).WithSchema(info.SchemaDiff, info.SchemaDiff, "").
		WithAllOfDisclaimers(false, info.SchemaDiff)
	// The item schema is always named, or a streamed item reads as the body
	// itself. The media type is left out if it is the only one, to stay concise.
	if info.itemSchema {
		change = model.PrependDetail(change, "item-schema-detail")
	}
	if info.includeMediaType {
		change = model.PrependDetail(change, "media-type-detail", info.MediaType)
	}
	return change
}

// AddedEnumValueAdjustments returns the facts about a value added to the enum
// of the body's own schema that alter how the change is judged.
func (info MediaTypeInfo) AddedEnumValueAdjustments(value any) adjust.List {
	return addedEnumValueAdjustments(schemawalk.Property{}, info.SchemaDiff, value, info.Referrers)
}

// RemovedEnumValueAdjustments is AddedEnumValueAdjustments for a value
// removed from the enum.
func (info MediaTypeInfo) RemovedEnumValueAdjustments(value any) adjust.List {
	return removedEnumValueAdjustments(schemawalk.Property{}, info.SchemaDiff, value, info.Referrers)
}

// Referrers returns the references to every schema under info.SchemaDiff
// (see schemawalk.Referrers).
func (info MediaTypeInfo) Referrers() schemawalk.Referrers {
	return info.referrers()
}

// WalkProperties invokes processor for every modified property under
// info.SchemaDiff that the schema walk reaches.
func (info MediaTypeInfo) WalkProperties(processor func(p MediaTypePropertyInfo)) {
	schemawalk.ModifiedProperties(info.SchemaDiff, func(property schemawalk.Property, propertyDiff *diff.SchemaDiff) {
		// A single-valued sub-schema present on one side only (items removed,
		// say) has a nil Base or Revision. Every property check reads both and
		// has nothing to say about a side that does not exist, so guard here
		// rather than in each of them.
		if propertyDiff == nil || propertyDiff.Base == nil || propertyDiff.Revision == nil {
			return
		}
		processor(MediaTypePropertyInfo{
			MediaTypeInfo: info,
			Property:      property,
			PropertyDiff:  propertyDiff,
		})
	})
}

// WalkAddedProperties invokes processor for every property added under
// info.SchemaDiff.
func (info MediaTypeInfo) WalkAddedProperties(processor func(p MediaTypeAddedOrRemovedPropertyInfo)) {
	schemawalk.AddedProperties(info.SchemaDiff, info.addedOrRemovedProperty(false, processor))
}

// WalkRemovedProperties invokes processor for every property removed under
// info.SchemaDiff.
func (info MediaTypeInfo) WalkRemovedProperties(processor func(p MediaTypeAddedOrRemovedPropertyInfo)) {
	schemawalk.DeletedProperties(info.SchemaDiff, info.addedOrRemovedProperty(true, processor))
}

func (info MediaTypeInfo) addedOrRemovedProperty(removed bool, processor func(p MediaTypeAddedOrRemovedPropertyInfo)) func(schemawalk.Property, *openapi3.Schema) {
	return func(property schemawalk.Property, schema *openapi3.Schema) {
		processor(MediaTypeAddedOrRemovedPropertyInfo{
			MediaTypeInfo: info,
			Property:      property,
			Schema:        schema,
			removed:       removed,
		})
	}
}

// WalkRequiredChanges invokes processor for every property of info.SchemaDiff
// or of a schema under it that became required or optional.
func (info MediaTypeInfo) WalkRequiredChanges(processor func(change RequiredChange)) {
	// the body schema itself: its properties are named without a path
	reportRequiredChanges(info.OpInfo, info.SchemaDiff, schemawalk.Property{}, info.NewChange, processor)
	info.WalkProperties(func(p MediaTypePropertyInfo) {
		reportRequiredChanges(info.OpInfo, p.PropertyDiff, p.Property, p.NewChange, processor)
	})
}
