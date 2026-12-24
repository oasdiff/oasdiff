package diffwalk

import "github.com/oasdiff/oasdiff/checker/internal/model"

// ParamPropertyInfo is what ParamInfo.WalkProperties hands its processor: a
// property, with the parameter it is in.
type ParamPropertyInfo struct {
	ParamInfo
	PropertyInfo
}

// NewChange returns a change to the property.
func (p ParamPropertyInfo) NewChange(id string, args []any, comment string) model.ApiChange {
	return p.addPropertyInfo(p.ParamInfo.NewChange(id, args, comment))
}
