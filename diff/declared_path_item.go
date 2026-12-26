package diff

import (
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
