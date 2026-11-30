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
	propertyPath string
	propertyName string
	underAllOf   bool
	propertyDiff *diff.SchemaDiff
	parent       *diff.SchemaDiff
}

// fullName returns the path of the property from the parameter's schema.
func (p paramPropertyInfo) fullName() string {
	return schemawalk.PropertyFullName(p.propertyPath, p.propertyName)
}

// newChange shadows the promoted parameter-level helper so the change records
// the property's own schema diff, and adds what the walk knows about the
// place it was found at.
func (p paramPropertyInfo) newChange(id string, args []any, comment string) ApiChange {
	return p.paramInfo.newChange(id, args, comment).WithSchema(p.paramDiff.SchemaDiff, p.propertyDiff, p.fullName()).
		WithAllOfDisclaimers(p.underAllOf, p.propertyDiff)
}

// paramAddedPropertyInfo is what paramInfo.walkAddedProperties hands its
// processor. An added property has a schema but no diff, so the change is
// recorded at the schema it was added to.
type paramAddedPropertyInfo struct {
	paramInfo
	propertyPath string
	propertyName string
	underAllOf   bool
	property     *openapi3.Schema
	parent       *diff.SchemaDiff
}

// fullName returns the path of the property from the parameter's schema.
func (p paramAddedPropertyInfo) fullName() string {
	return schemawalk.PropertyFullName(p.propertyPath, p.propertyName)
}

func (p paramAddedPropertyInfo) newChange(id string, args []any, comment string) ApiChange {
	return p.paramInfo.newChange(id, args, comment).WithSchema(p.paramDiff.SchemaDiff, p.parent, p.fullName()).
		WithAllOfDisclaimers(p.underAllOf, nil)
}
