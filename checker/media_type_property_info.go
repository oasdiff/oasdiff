package checker

import (
	"github.com/getkin/kin-openapi/openapi3"

	"github.com/oasdiff/oasdiff/checker/internal/schemawalk"
	"github.com/oasdiff/oasdiff/diff"
)

// mediaTypePropertyInfo is what walkProperties hands its processor. It embeds
// mediaTypeInfo so the body-level helpers are promoted onto it.
type mediaTypePropertyInfo struct {
	mediaTypeInfo
	schemawalk.Property
	propertyDiff *diff.SchemaDiff
}

// newChange shadows the promoted body-level helper so the change records the
// property's own schema diff rather than the body's: the second WithSchema
// call replaces the first.
func (p mediaTypePropertyInfo) newChange(id string, args []any, comment string) ApiChange {
	return p.mediaTypeInfo.newChange(id, args, comment).WithSchema(p.schemaDiff, p.propertyDiff, p.FullName()).
		WithAllOfDisclaimers(p.UnderAllOf, p.propertyDiff).
		withPropertyGuards(p.propertyDiff).
		withNegated(p.Negated)
}

// mediaTypeAddedOrRemovedPropertyInfo is what walkAddedProperties and
// walkRemovedProperties hand their processor. Such a property is on one side
// only, so it has a schema but no diff, and the change is recorded at the
// schema it was added to or removed from.
type mediaTypeAddedOrRemovedPropertyInfo struct {
	mediaTypeInfo
	schemawalk.Property
	property *openapi3.Schema
}

// newChange shadows the promoted body-level helper so the change records
// where the property was added or removed.
func (p mediaTypeAddedOrRemovedPropertyInfo) newChange(id string, args []any, comment string) ApiChange {
	return p.mediaTypeInfo.newChange(id, args, comment).WithSchema(p.schemaDiff, p.Parent, p.FullName()).
		WithAllOfDisclaimers(p.UnderAllOf, nil).
		withNegated(p.Negated)
}

// rejectedByBaseClients reports whether a client that validates a response
// against the base rejects this added property: the object it was added to
// had additionalProperties: false, which did not admit the name. A writeOnly
// property is never in a response.
func (p mediaTypeAddedOrRemovedPropertyInfo) rejectedByBaseClients() bool {
	return !p.property.WriteOnly && p.Parent != nil && rejectsUndeclaredProperty(p.Parent.Base, p.Name)
}
