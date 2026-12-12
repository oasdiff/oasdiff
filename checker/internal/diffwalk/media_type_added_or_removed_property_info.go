package diffwalk

import (
	"github.com/getkin/kin-openapi/openapi3"

	"github.com/oasdiff/oasdiff/checker/internal/model"
	"github.com/oasdiff/oasdiff/checker/internal/schemawalk"
)

// MediaTypeAddedOrRemovedPropertyInfo is what WalkAddedProperties and
// WalkRemovedProperties hand their processor. Such a property is on one side
// only, so it has a schema but no diff, and the change is recorded at the
// schema it was added to or removed from.
type MediaTypeAddedOrRemovedPropertyInfo struct {
	MediaTypeInfo
	schemawalk.Property
	Schema *openapi3.Schema
	// removed is set for a property that was removed, and not for one that
	// was added.
	removed bool
}

// NewChange shadows the promoted body-level helper so the change records
// where the property was added or removed.
func (p MediaTypeAddedOrRemovedPropertyInfo) NewChange(id string, args []any, comment string) model.ApiChange {
	return p.MediaTypeInfo.NewChange(id, args, comment).WithSchema(p.SchemaDiff, p.Parent, p.FullName()).
		WithAllOfDisclaimers(p.UnderAllOf, nil).
		WithAdjustments(addedOrRemovedAdjustments(p.direction, p.References, p.Property, p.removed))
}
