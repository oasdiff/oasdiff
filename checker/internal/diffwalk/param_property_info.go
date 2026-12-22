package diffwalk

import (
	"github.com/oasdiff/oasdiff/checker/internal/adjust"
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

// AddedEnumValueAdjustments returns the facts about a value added to the enum
// of the property that alter how the change is judged.
func (p ParamPropertyInfo) AddedEnumValueAdjustments(value any) adjust.List {
	return addedEnumValueAdjustments(p.Property, p.PropertyDiff, value, p.Referrers)
}

// RemovedEnumValueAdjustments is AddedEnumValueAdjustments for a value
// removed from the enum.
func (p ParamPropertyInfo) RemovedEnumValueAdjustments(value any) adjust.List {
	return removedEnumValueAdjustments(p.Property, p.PropertyDiff, value, p.Referrers)
}
