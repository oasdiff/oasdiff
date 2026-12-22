package diffwalk

import "github.com/oasdiff/oasdiff/checker/internal/model"

// MediaTypeAddedOrRemovedPropertyInfo is what MediaTypeInfo.WalkAddedProperties
// and WalkRemovedProperties hand their processor: a property that was added
// or removed, with the body it is in.
type MediaTypeAddedOrRemovedPropertyInfo struct {
	MediaTypeInfo
	AddedOrRemovedPropertyInfo
}

// NewChange returns a change at the schema the property was added to or
// removed from.
func (p MediaTypeAddedOrRemovedPropertyInfo) NewChange(id string, args []any, comment string) model.ApiChange {
	return p.addPropertyInfo(p.MediaTypeInfo.NewChange(id, args, comment))
}
