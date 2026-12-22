package diffwalk

import (
	"github.com/oasdiff/oasdiff/checker/internal/model"
	"github.com/oasdiff/oasdiff/checker/internal/schemawalk"
)

// MediaTypeInfo is what WalkModifiedRequestBodySchemas and WalkModifiedResponseSchemas
// hand their processors.
//
// ResponseStatus is empty for request bodies and carries the status code for
// responses.
type MediaTypeInfo struct {
	SchemaInfo
	OpInfo           OpInfo
	ResponseStatus   string
	MediaType        string
	MediaTypeDetails string
}

// formatMediaTypeDetails returns media type context for messages.
// Returns empty string if only one media type exists to keep messages concise.
func formatMediaTypeDetails(mediaType string, totalMediaTypes int) string {
	if totalMediaTypes <= 1 {
		return ""
	}
	return "(media type: " + mediaType + ")"
}

// NewChange returns an model.ApiChange with info's plumbing pre-filled, for the
// caller to decorate further.
//
// It does not append ResponseStatus to args, though response checks generally
// pass it: each check ID's args shape is fixed at the localization layer, so
// the check owns that decision.
func (info MediaTypeInfo) NewChange(id string, args []any, comment string) model.ApiChange {
	return info.addSchemaInfo(info.OpInfo.NewChange(id, args, comment)).WithDetails(info.MediaTypeDetails)
}

// WalkProperties invokes processor for every modified property under
// info.SchemaDiff that the schema walk reaches.
func (info MediaTypeInfo) WalkProperties(processor func(p MediaTypePropertyInfo)) {
	info.walkProperties(func(p PropertyInfo) {
		processor(MediaTypePropertyInfo{MediaTypeInfo: info, PropertyInfo: p})
	})
}

// WalkAddedProperties invokes processor for every property added under
// info.SchemaDiff.
func (info MediaTypeInfo) WalkAddedProperties(processor func(p MediaTypeAddedOrRemovedPropertyInfo)) {
	info.walkAddedProperties(func(p AddedOrRemovedPropertyInfo) {
		processor(MediaTypeAddedOrRemovedPropertyInfo{MediaTypeInfo: info, AddedOrRemovedPropertyInfo: p})
	})
}

// WalkRemovedProperties invokes processor for every property removed under
// info.SchemaDiff.
func (info MediaTypeInfo) WalkRemovedProperties(processor func(p MediaTypeAddedOrRemovedPropertyInfo)) {
	info.walkRemovedProperties(func(p AddedOrRemovedPropertyInfo) {
		processor(MediaTypeAddedOrRemovedPropertyInfo{MediaTypeInfo: info, AddedOrRemovedPropertyInfo: p})
	})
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
