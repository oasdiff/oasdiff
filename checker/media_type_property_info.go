package checker

import (
	"github.com/getkin/kin-openapi/openapi3"

	"github.com/oasdiff/oasdiff/diff"
)

// propertyInfo is what walkProperties hands its processor. It embeds
// mediaTypeInfo so the body-level helpers are promoted onto it.
type propertyInfo struct {
	mediaTypeInfo
	propertyLocation
	propertyDiff *diff.SchemaDiff
}

// newChange shadows the promoted body-level helper so the change records the
// property's own schema diff rather than the body's: the second WithSchema
// call replaces the first.
func (p propertyInfo) newChange(id string, args []any, comment string) ApiChange {
	return p.mediaTypeInfo.newChange(id, args, comment).WithSchema(p.schemaDiff, p.propertyDiff, p.fullName()).
		WithAllOfDisclaimers(p.underAllOf, p.propertyDiff).
		WithGuards(propertyGuards(p.propertyDiff)).
		WithNegated(p.negated)
}

// addedOrRemovedPropertyInfo is what walkAddedProperties and
// walkRemovedProperties hand their processor. Such a property is on one side
// only, so it has a schema but no diff, and the change is recorded at the
// schema it was added to or removed from.
type addedOrRemovedPropertyInfo struct {
	mediaTypeInfo
	propertyLocation
	property *openapi3.Schema
}

// newChange shadows the promoted body-level helper so the change records
// where the property was added or removed.
func (p addedOrRemovedPropertyInfo) newChange(id string, args []any, comment string) ApiChange {
	return p.mediaTypeInfo.newChange(id, args, comment).WithSchema(p.schemaDiff, p.parent, p.fullName()).
		WithAllOfDisclaimers(p.underAllOf, nil).
		WithNegated(p.negated)
}
