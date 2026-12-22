package diffwalk

import (
	"github.com/oasdiff/oasdiff/checker/internal/model"
	"github.com/oasdiff/oasdiff/checker/internal/schemawalk"
	"github.com/oasdiff/oasdiff/checker/rules"
	"github.com/oasdiff/oasdiff/diff"
)

// ParamInfo is what WalkModifiedParameters hands its processor.
type ParamInfo struct {
	SchemaInfo
	OpInfo    OpInfo
	Location  string
	ParamName string
	ParamDiff *diff.ParameterDiff
}

// newParamInfo returns the info of a parameter. Its SchemaDiff is the schema
// diff of paramDiff.
func newParamInfo(opInfo OpInfo, location, name string, paramDiff *diff.ParameterDiff) ParamInfo {
	return ParamInfo{
		SchemaInfo: newSchemaInfo(paramDiff.SchemaDiff, rules.DirectionRequest),
		OpInfo:     opInfo,
		Location:   location,
		ParamName:  name,
		ParamDiff:  paramDiff,
	}
}

// NewChange returns a change to the parameter's own schema.
func (p ParamInfo) NewChange(id string, args []any, comment string) model.ApiChange {
	return p.addSchemaInfo(p.OpInfo.NewChange(id, args, comment))
}

// WalkProperties invokes processor for every modified property under the
// parameter's schema that the schema walk reaches.
func (p ParamInfo) WalkProperties(processor func(prop ParamPropertyInfo)) {
	p.walkProperties(func(prop PropertyInfo) {
		processor(ParamPropertyInfo{ParamInfo: p, PropertyInfo: prop})
	})
}

// WalkAddedProperties invokes processor for every property added under the
// parameter's schema.
func (p ParamInfo) WalkAddedProperties(processor func(prop ParamAddedOrRemovedPropertyInfo)) {
	p.walkAddedProperties(func(prop AddedOrRemovedPropertyInfo) {
		processor(ParamAddedOrRemovedPropertyInfo{ParamInfo: p, AddedOrRemovedPropertyInfo: prop})
	})
}

// WalkRemovedProperties invokes processor for every property removed under
// the parameter's schema.
func (p ParamInfo) WalkRemovedProperties(processor func(prop ParamAddedOrRemovedPropertyInfo)) {
	p.walkRemovedProperties(func(prop AddedOrRemovedPropertyInfo) {
		processor(ParamAddedOrRemovedPropertyInfo{ParamInfo: p, AddedOrRemovedPropertyInfo: prop})
	})
}

// WalkPropertiesBecameRequired invokes processor for every property of the
// parameter's schema or of a schema under it that became required. A
// read-only property is skipped: a parameter is sent in a request, and a
// read-only property is not.
func (p ParamInfo) WalkPropertiesBecameRequired(processor func(change RequiredChange)) {
	becameRequired := func(change RequiredChange) {
		if !change.Added || change.Revision.ReadOnly {
			return
		}
		processor(change)
	}

	root := p.SchemaDiff
	// the parameter's schema itself: its properties are named without a path
	reportRequiredChanges(p.OpInfo, root, schemawalk.Property{}, p.NewChange, becameRequired)
	p.WalkProperties(func(prop ParamPropertyInfo) {
		reportRequiredChanges(p.OpInfo, prop.PropertyDiff, prop.Property, prop.NewChange, func(change RequiredChange) {
			// The walk is at the schema that lists the property as required,
			// and the change is about the property, so it is recorded there.
			change.NewChange = change.NewChange.WithSchema(root, change.SchemaDiff, change.Path)
			becameRequired(change)
		})
	})
}
