package diffwalk

import (
	"github.com/oasdiff/oasdiff/checker/internal/adjust"
	"github.com/oasdiff/oasdiff/checker/internal/model"
	"github.com/oasdiff/oasdiff/checker/internal/schemawalk"
	"github.com/oasdiff/oasdiff/diff"
)

// PropertyInfo is a modified property, or another schema, that the walk
// reached under the schema of a body or of a parameter.
type PropertyInfo struct {
	schemawalk.Property
	PropertyDiff *diff.SchemaDiff
	root         SchemaInfo
}

// addPropertyInfo records that change is in the property, and adds what the walk
// knows about the place it was found at.
func (p PropertyInfo) addPropertyInfo(change model.ApiChange) model.ApiChange {
	return change.WithSchema(p.root.SchemaDiff, p.PropertyDiff, p.FullName()).
		WithAllOfDisclaimers(p.UnderAllOf, p.PropertyDiff).
		WithAdjustments(PropertyAdjustments(p.Property, p.PropertyDiff))
}

// AddedEnumValueAdjustments returns the facts about a value added to the enum
// of the property that alter how the change is judged.
func (p PropertyInfo) AddedEnumValueAdjustments(value any) adjust.List {
	return addedEnumValueAdjustments(p.Property, p.PropertyDiff, value, p.root.Referrers)
}

// RemovedEnumValueAdjustments is AddedEnumValueAdjustments for a value
// removed from the enum.
func (p PropertyInfo) RemovedEnumValueAdjustments(value any) adjust.List {
	return removedEnumValueAdjustments(p.Property, p.PropertyDiff, value, p.root.Referrers)
}
