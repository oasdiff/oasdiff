package diffwalk

import "github.com/oasdiff/oasdiff/checker/internal/model"

// MediaTypePropertyInfo is what MediaTypeInfo.WalkProperties hands its
// processor: a property, with the body it is in.
type MediaTypePropertyInfo struct {
	MediaTypeInfo
	PropertyInfo
}

// NewChange returns a change to the property.
func (p MediaTypePropertyInfo) NewChange(id string, args []any, comment string) model.ApiChange {
	return p.addPropertyInfo(p.MediaTypeInfo.NewChange(id, args, comment))
}
