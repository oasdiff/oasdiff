package diffwalk

import (
	"github.com/oasdiff/oasdiff/checker/internal/model"
	"github.com/oasdiff/oasdiff/checker/internal/schemawalk"
	"github.com/oasdiff/oasdiff/diff"
)

// ParamPropertyInfo is what ParamInfo.WalkProperties hands its processor. It
// embeds ParamInfo so the parameter-level fields are promoted onto it.
type ParamPropertyInfo struct {
	ParamInfo
	schemawalk.Property
	PropertyDiff *diff.SchemaDiff
}

// NewChange shadows the promoted parameter-level helper so the change records
// the property's own schema diff, and adds what the walk knows about the
// place it was found at.
func (p ParamPropertyInfo) NewChange(id string, args []any, comment string) model.ApiChange {
	return p.ParamInfo.NewChange(id, args, comment).WithSchema(p.ParamDiff.SchemaDiff, p.PropertyDiff, p.FullName()).
		WithAllOfDisclaimers(p.UnderAllOf, p.PropertyDiff).
		WithAdjustments(PropertyAdjustments(p.Property, p.PropertyDiff))
}
