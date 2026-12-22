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

// NewChange returns a change to the body's own schema.
//
// It does not add ResponseStatus to args: the message of each check id fixes
// its args, so a response check passes the status itself.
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
