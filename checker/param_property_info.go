package checker

import (
	"github.com/getkin/kin-openapi/openapi3"

	"github.com/oasdiff/oasdiff/checker/internal/schemawalk"
	"github.com/oasdiff/oasdiff/diff"
)

// paramPropertyInfo is what paramInfo.walkProperties hands its processor. It
// embeds paramInfo so the parameter-level fields are promoted onto it.
type paramPropertyInfo struct {
	paramInfo
	schemawalk.Property
	propertyDiff *diff.SchemaDiff
}

// newChange shadows the promoted parameter-level helper so the change records
// the property's own schema diff, and adds what the walk knows about the
// place it was found at.
func (p paramPropertyInfo) newChange(id string, args []any, comment string) ApiChange {
	return p.paramInfo.newChange(id, args, comment).WithSchema(p.paramDiff.SchemaDiff, p.propertyDiff, p.FullName()).
		WithAllOfDisclaimers(p.UnderAllOf, p.propertyDiff).
		withAdjustments(propertyAdjustments(p.Property, p.propertyDiff))
}

// paramAddedOrRemovedPropertyInfo is what paramInfo.walkAddedProperties and
// walkRemovedProperties hand their processor. Such a property is on one side
// only, so it has a schema but no diff, and the change is recorded at the
// schema it was added to or removed from.
type paramAddedOrRemovedPropertyInfo struct {
	paramInfo
	schemawalk.Property
	property *openapi3.Schema
}

func (p paramAddedOrRemovedPropertyInfo) newChange(id string, args []any, comment string) ApiChange {
	return p.paramInfo.newChange(id, args, comment).WithSchema(p.paramDiff.SchemaDiff, p.Parent, p.FullName()).
		WithAllOfDisclaimers(p.UnderAllOf, nil).
		withAdjustments(propertyAdjustments(p.Property, nil))
}
