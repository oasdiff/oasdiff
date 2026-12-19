package diff

import (
	"github.com/getkin/kin-openapi/openapi3"
	"github.com/oasdiff/oasdiff/load"
)

// composedSpecs is the specs of one side of a composed comparison, merged
// into one set of paths and one of webhooks.
type composedSpecs struct {
	documents map[*openapi3.Operation]*openapi3.T
	paths     *openapi3.Paths
	webhooks  map[string]*openapi3.PathItem
}

func newComposedSpecs(specs []*load.SpecInfo, includePathParams bool) (*composedSpecs, error) {
	paths, err := mergedPaths(specs, includePathParams)
	if err != nil {
		return nil, err
	}
	webhooks, err := mergedWebhooks(specs)
	if err != nil {
		return nil, err
	}
	// Merge retains the winning operation pointer, even when two methods
	// of the same path come from different documents.
	documents := make(map[*openapi3.Operation]*openapi3.T)
	for _, spec := range specs {
		for _, items := range []map[string]*openapi3.PathItem{spec.Spec.Paths.Map(), spec.Spec.Webhooks} {
			for _, item := range items {
				for _, op := range item.Operations() {
					documents[op] = spec.Spec
				}
			}
		}
	}
	return &composedSpecs{paths: paths, webhooks: webhooks, documents: documents}, nil
}
