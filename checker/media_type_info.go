package checker

import (
	"github.com/getkin/kin-openapi/openapi3"

	"github.com/oasdiff/oasdiff/checker/internal/schemawalk"
	"github.com/oasdiff/oasdiff/diff"
)

// mediaTypeInfo is what the walkers in this file hand their processors.
//
// responseStatus is empty for request bodies and carries the status code for
// responses.
type mediaTypeInfo struct {
	path             string
	method           string
	responseStatus   string
	operationItem    *diff.MethodDiff
	mediaType        string
	mediaTypeDetails string
	schemaDiff       *diff.SchemaDiff

	config            *Config
	operationsSources diff.OperationsSourcesMap
}

// newChange returns an ApiChange with info's plumbing pre-filled, for the
// caller to decorate further.
//
// It does not append responseStatus to args, though response checks generally
// pass it: each check ID's args shape is fixed at the localization layer, so
// the check owns that decision.
func (info mediaTypeInfo) newChange(id string, args []any, comment string) ApiChange {
	return NewApiChange(
		id,
		info.config,
		args,
		comment,
		info.operationsSources,
		info.operationItem.Revision,
		info.method,
		info.path,
	).WithSchema(info.schemaDiff, info.schemaDiff, "").WithDetails(info.mediaTypeDetails).
		WithAllOfDisclaimers(false, info.schemaDiff)
}

// walkProperties invokes processor for every modified property under
// info.schemaDiff that schemawalk.Walker reaches.
func (info mediaTypeInfo) walkProperties(processor func(p propertyInfo)) {
	if info.schemaDiff == nil {
		return
	}
	schemawalk.Walker{Enter: func(propertyPath, propertyName string, propertyDiff, parent *diff.SchemaDiff, underAllOf bool) {
		// A single-valued sub-schema present on one side only (items removed,
		// say) has a nil Base or Revision. Every property check reads both and
		// has nothing to say about a side that does not exist, so guard here
		// rather than in each of them.
		if propertyDiff == nil || propertyDiff.Base == nil || propertyDiff.Revision == nil {
			return
		}
		processor(propertyInfo{
			mediaTypeInfo: info,
			underAllOf:    underAllOf,
			propertyPath:  propertyPath,
			propertyName:  propertyName,
			propertyDiff:  propertyDiff,
			parent:        parent,
		})
	}}.Walk(info.schemaDiff)
}

// propertyInfo is what walkProperties hands its processor. It embeds
// mediaTypeInfo so the body-level helpers are promoted onto it.
type propertyInfo struct {
	mediaTypeInfo
	propertyPath string
	propertyName string
	underAllOf   bool
	propertyDiff *diff.SchemaDiff
	parent       *diff.SchemaDiff
}

// newChange shadows the promoted body-level helper so the change records the
// property's own schema diff rather than the body's: the second WithSchema
// call replaces the first.
func (p propertyInfo) newChange(id string, args []any, comment string) ApiChange {
	return p.mediaTypeInfo.newChange(id, args, comment).WithSchema(p.schemaDiff, p.propertyDiff, schemawalk.PropertyFullName(p.propertyPath, p.propertyName)).
		WithAllOfDisclaimers(p.underAllOf, p.propertyDiff).
		WithGuards(propertyGuards(p.propertyDiff))
}

// walkAddedProperties invokes processor for every property added under
// info.schemaDiff.
func (info mediaTypeInfo) walkAddedProperties(processor func(p addedOrRemovedPropertyInfo)) {
	schemawalk.AddedProperties(info.schemaDiff, info.addedOrRemovedProperty(processor))
}

// walkRemovedProperties invokes processor for every property removed under
// info.schemaDiff.
func (info mediaTypeInfo) walkRemovedProperties(processor func(p addedOrRemovedPropertyInfo)) {
	schemawalk.DeletedProperties(info.schemaDiff, info.addedOrRemovedProperty(processor))
}

func (info mediaTypeInfo) addedOrRemovedProperty(processor func(p addedOrRemovedPropertyInfo)) func(string, string, *openapi3.Schema, *diff.SchemaDiff, bool) {
	return func(propertyPath string, propertyName string, property *openapi3.Schema, parent *diff.SchemaDiff, underAllOf bool) {
		processor(addedOrRemovedPropertyInfo{
			mediaTypeInfo: info,
			propertyPath:  propertyPath,
			propertyName:  propertyName,
			underAllOf:    underAllOf,
			property:      property,
			parent:        parent,
		})
	}
}

// addedOrRemovedPropertyInfo is what walkAddedProperties and
// walkRemovedProperties hand their processor. Such a property is on one side
// only, so it has a schema but no diff, and the change is recorded at the
// schema it was added to or removed from.
type addedOrRemovedPropertyInfo struct {
	mediaTypeInfo
	propertyPath string
	propertyName string
	underAllOf   bool
	property     *openapi3.Schema
	parent       *diff.SchemaDiff
}

// fullName returns the path of the property from the body's schema.
func (p addedOrRemovedPropertyInfo) fullName() string {
	return schemawalk.PropertyFullName(p.propertyPath, p.propertyName)
}

// newChange shadows the promoted body-level helper so the change records
// where the property was added or removed.
func (p addedOrRemovedPropertyInfo) newChange(id string, args []any, comment string) ApiChange {
	return p.mediaTypeInfo.newChange(id, args, comment).WithSchema(p.schemaDiff, p.parent, p.fullName()).
		WithAllOfDisclaimers(p.underAllOf, nil)
}
