package checker

import (
	"github.com/getkin/kin-openapi/openapi3"

	"github.com/oasdiff/oasdiff/diff"
)

// paramPropertyInfo is what paramInfo.walkProperties hands its processor. It
// embeds paramInfo so the parameter-level fields are promoted onto it.
type paramPropertyInfo struct {
	paramInfo
	propertyLocation
	propertyDiff *diff.SchemaDiff
}

// newChange shadows the promoted parameter-level helper so the change records
// the property's own schema diff, and adds what the walk knows about the
// place it was found at.
func (p paramPropertyInfo) newChange(id string, args []any, comment string) ApiChange {
	return p.paramInfo.newChange(id, args, comment).WithSchema(p.paramDiff.SchemaDiff, p.propertyDiff, p.fullName()).
		WithAllOfDisclaimers(p.underAllOf, p.propertyDiff).
		WithGuards(p.guards())
}

// paramAddedPropertyInfo is what paramInfo.walkAddedProperties hands its
// processor. An added property has a schema but no diff, so the change is
// recorded at the schema it was added to.
type paramAddedPropertyInfo struct {
	paramInfo
	propertyLocation
	property *openapi3.Schema
}

func (p paramAddedPropertyInfo) newChange(id string, args []any, comment string) ApiChange {
	return p.paramInfo.newChange(id, args, comment).WithSchema(p.paramDiff.SchemaDiff, p.parent, p.fullName()).
		WithAllOfDisclaimers(p.underAllOf, nil).
		WithGuards(p.guards())
}
