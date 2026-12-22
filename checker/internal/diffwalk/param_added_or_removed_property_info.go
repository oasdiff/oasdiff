package diffwalk

import "github.com/oasdiff/oasdiff/checker/internal/model"

// ParamAddedOrRemovedPropertyInfo is what ParamInfo.WalkAddedProperties and
// WalkRemovedProperties hand their processor: a property that was added or
// removed, with the parameter it is in.
type ParamAddedOrRemovedPropertyInfo struct {
	ParamInfo
	AddedOrRemovedPropertyInfo
}

// NewChange returns a change at the schema the property was added to or
// removed from.
func (p ParamAddedOrRemovedPropertyInfo) NewChange(id string, args []any, comment string) model.ApiChange {
	return p.addPropertyInfo(p.ParamInfo.NewChange(id, args, comment))
}
