package diffwalk

import (
	"maps"
	"slices"

	"github.com/oasdiff/oasdiff/checker/internal/model"
	"github.com/oasdiff/oasdiff/checker/rules"
	"github.com/oasdiff/oasdiff/diff"
)

// ParamInfo is what WalkModifiedParameters hands its processor.
type ParamInfo struct {
	SchemaInfo
	OpInfo    OpInfo
	Location  string
	ParamName string
	ParamDiff *diff.ParameterDiff
	// MediaType is the media type of the parameter's value if the parameter
	// uses content, and empty if it uses schema.
	MediaType string
}

// newParamInfo returns the info of a parameter. Its SchemaDiff is the diff of
// the schema that describes the parameter's value: the parameter's own, or the
// one of its media type if the parameter uses content.
func newParamInfo(opInfo OpInfo, location, name string, paramDiff *diff.ParameterDiff) ParamInfo {
	schemaDiff, mediaType := paramSchemaDiff(paramDiff)
	return ParamInfo{
		SchemaInfo: newSchemaInfo(schemaDiff, rules.DirectionRequest),
		OpInfo:     opInfo,
		Location:   location,
		ParamName:  name,
		ParamDiff:  paramDiff,
		MediaType:  mediaType,
	}
}

// paramSchemaDiff returns the diff of the schema that describes the value of
// a parameter, and its media type if the parameter uses content. The content
// of a parameter must have one entry; of more, the first by name is taken, so
// that every check sees the same one.
func paramSchemaDiff(paramDiff *diff.ParameterDiff) (*diff.SchemaDiff, string) {
	if paramDiff.ContentDiff == nil || len(paramDiff.ContentDiff.MediaTypeModified) == 0 {
		return paramDiff.SchemaDiff, ""
	}
	mediaType := slices.Min(slices.Collect(maps.Keys(paramDiff.ContentDiff.MediaTypeModified)))
	return paramDiff.ContentDiff.MediaTypeModified[mediaType].SchemaDiff, mediaType
}

// NewChange returns a change to the parameter's own schema.
func (p ParamInfo) NewChange(id string, args []any, comment string) model.ApiChange {
	return p.addSchemaInfo(p.OpInfo.NewChange(id, args, comment))
}

// WalkProperties invokes processor for every modified property under the
// parameter's schema that the schema walk reaches.
func (p ParamInfo) WalkProperties(processor func(prop ParamPropertyInfo)) {
	p.walkProperties(func(prop PropertyInfo) {
		processor(ParamPropertyInfo{ParamInfo: p, PropertyInfo: prop})
	})
}

// WalkAddedProperties invokes processor for every property added under the
// parameter's schema.
func (p ParamInfo) WalkAddedProperties(processor func(prop ParamAddedOrRemovedPropertyInfo)) {
	p.walkAddedProperties(func(prop AddedOrRemovedPropertyInfo) {
		processor(ParamAddedOrRemovedPropertyInfo{ParamInfo: p, AddedOrRemovedPropertyInfo: prop})
	})
}

// WalkRemovedProperties invokes processor for every property removed under
// the parameter's schema.
func (p ParamInfo) WalkRemovedProperties(processor func(prop ParamAddedOrRemovedPropertyInfo)) {
	p.walkRemovedProperties(func(prop AddedOrRemovedPropertyInfo) {
		processor(ParamAddedOrRemovedPropertyInfo{ParamInfo: p, AddedOrRemovedPropertyInfo: prop})
	})
}

// WalkPropertiesBecameRequired invokes processor for every property of the
// parameter's schema or of a schema under it that became required. A
// read-only property is skipped: a parameter is sent in a request, and a
// read-only property is not.
func (p ParamInfo) WalkPropertiesBecameRequired(processor func(change RequiredChange)) {
	p.walkRequiredChanges(p.OpInfo, p.NewChange, func(change RequiredChange) {
		if !change.Added || change.Revision.ReadOnly {
			return
		}
		processor(change)
	})
}
