package diffwalk

import (
	"github.com/getkin/kin-openapi/openapi3"

	"github.com/oasdiff/oasdiff/checker/internal/model"
	"github.com/oasdiff/oasdiff/checker/internal/schemawalk"
)

// ParamAddedOrRemovedPropertyInfo is what ParamInfo.WalkAddedProperties and
// WalkRemovedProperties hand their processor. Such a property is on one side
// only, so it has a schema but no diff, and the change is recorded at the
// schema it was added to or removed from.
type ParamAddedOrRemovedPropertyInfo struct {
	ParamInfo
	schemawalk.Property
	Schema *openapi3.Schema
}

func (p ParamAddedOrRemovedPropertyInfo) NewChange(id string, args []any, comment string) model.ApiChange {
	return p.ParamInfo.NewChange(id, args, comment).WithSchema(p.ParamDiff.SchemaDiff, p.Parent, p.FullName()).
		WithAllOfDisclaimers(p.UnderAllOf, nil).
		WithAdjustments(PropertyAdjustments(p.Property, nil))
}
