package diff

import (
	"github.com/getkin/kin-openapi/openapi3"
	"github.com/oasdiff/oasdiff/load"
)

// composedSpecs is the specs of one side of a composed comparison, merged
// into one set of paths and one of webhooks.
type composedSpecs struct {
	paths             *openapi3.Paths
	webhooks          map[string]*openapi3.PathItem
	operationsSources OperationsSourcesMap // of the operations of the paths
}

func newComposedSpecs(specs []*load.SpecInfo, includePathParams bool) (*composedSpecs, error) {
	paths, operationsSources, err := mergedPaths(specs, includePathParams)
	if err != nil {
		return nil, err
	}
	webhooks, err := mergedWebhooks(specs)
	if err != nil {
		return nil, err
	}
	return &composedSpecs{paths: paths, webhooks: webhooks, operationsSources: operationsSources}, nil
}
