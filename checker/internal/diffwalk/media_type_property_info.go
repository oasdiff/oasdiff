package diffwalk

import (
	"github.com/oasdiff/oasdiff/checker/internal/model"
	"github.com/oasdiff/oasdiff/checker/internal/schemawalk"
	"github.com/oasdiff/oasdiff/diff"
)

// MediaTypePropertyInfo is what WalkProperties hands its processor. It embeds
// MediaTypeInfo so the body-level helpers are promoted onto it.
type MediaTypePropertyInfo struct {
	MediaTypeInfo
	schemawalk.Property
	PropertyDiff *diff.SchemaDiff
}

// NewChange shadows the promoted body-level helper so the change records the
// property's own schema diff rather than the body's: the second WithSchema
// call replaces the first.
func (p MediaTypePropertyInfo) NewChange(id string, args []any, comment string) model.ApiChange {
	return p.MediaTypeInfo.NewChange(id, args, comment).WithSchema(p.SchemaDiff, p.PropertyDiff, p.FullName()).
		WithAllOfDisclaimers(p.UnderAllOf, p.PropertyDiff).
		WithAdjustments(PropertyAdjustments(p.Property, p.PropertyDiff))
}
