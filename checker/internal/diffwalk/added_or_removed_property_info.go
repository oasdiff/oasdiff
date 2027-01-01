package diffwalk

import (
	"github.com/getkin/kin-openapi/openapi3"
	"github.com/oasdiff/oasdiff/checker/internal/model"
	"github.com/oasdiff/oasdiff/checker/internal/schemawalk"
)

// AddedOrRemovedPropertyInfo is a property that was added or removed under
// the schema of a body or of a parameter. Such a property is on one side
// only, so it has a schema but no diff.
type AddedOrRemovedPropertyInfo struct {
	schemawalk.Property
	Schema  *openapi3.Schema
	removed bool // whether the property was removed (true) or added (false)
	root    SchemaInfo
}

// addPropertyInfo records that change is at the schema the property was added to or
// removed from, and adds what the walk knows about that place.
func (p AddedOrRemovedPropertyInfo) addPropertyInfo(change model.ApiChange) model.ApiChange {
	return change.WithSchema(p.root.SchemaDiff, p.Parent, p.FullName()).
		WithAllOfDisclaimers(p.UnderAllOf, nil).
		WithAdjustments(addedOrRemovedAdjustments(p.root.direction, p.root.Referrers, p.Property, p.removed))
}
