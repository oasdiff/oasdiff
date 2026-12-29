package diff

import (
	"maps"
	"slices"

	"cloud.google.com/go/civil"
	"github.com/getkin/kin-openapi/openapi3"
)

// declaredPathItem is a path item as it is declared: in a spec, under a path.
type declaredPathItem struct {
	spec     namedSpec
	path     string // the path, or the name of the webhook
	pathItem *openapi3.PathItem
}

// sinceDate returns the x-since-date of an operation of the path item.
func (declared declaredPathItem) sinceDate(method string, operation *openapi3.Operation, webhook bool) (civil.Date, error) {
	since, err := sinceDateFrom(*declared.pathItem, *operation)
	if err != nil {
		return since, invalidSinceDateError(declared.spec.name, method, getPathPrefix(webhook)+declared.path, err)
	}
	return since, nil
}

// parametersNamedAs returns the parameters of the path item, with its path
// parameters named as in the path of other.
func (declared declaredPathItem) parametersNamedAs(other declaredPathItem) openapi3.Parameters {
	return renamePathParameters(declared.pathItem.Parameters, pathParameterNames(declared.path, other.path))
}

// declaredPathItems returns the path items of the spec: those of its webhooks, or of its paths.
// They are sorted by name, so a duplicate is reported the same way on every run.
func declaredPathItems(s namedSpec, webhook bool) ([]declaredPathItem, error) {
	pathItems := s.spec.Paths.Map()
	if webhook {
		pathItems = s.spec.Webhooks
	}
	result := make([]declaredPathItem, 0, len(pathItems))
	for _, path := range slices.Sorted(maps.Keys(pathItems)) {
		pathItem := pathItems[path]
		if pathItem == nil {
			return nil, errPathItemNil
		}
		result = append(result, declaredPathItem{spec: s, path: path, pathItem: pathItem})
	}
	return result, nil
}
