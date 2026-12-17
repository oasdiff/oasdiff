package diff

import (
	"github.com/getkin/kin-openapi/openapi3"
	"github.com/oasdiff/oasdiff/load"
)

// composedSpecs is the specs of one side of a composed comparison, merged
// into one set of paths and one of webhooks.
type composedSpecs struct {
	roots    map[*openapi3.Operation]SecurityRoot
	paths    *openapi3.Paths
	webhooks map[string]*openapi3.PathItem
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
	roots := make(map[*openapi3.Operation]SecurityRoot)
	for _, spec := range specs {
		root := SecurityRoot{Requirements: spec.Spec.Security, Origin: spec.Spec.Origin}
		for _, items := range []map[string]*openapi3.PathItem{spec.Spec.Paths.Map(), spec.Spec.Webhooks} {
			for _, item := range items {
				for _, op := range item.Operations() {
					roots[op] = root
				}
			}
		}
	}
	return &composedSpecs{paths: paths, webhooks: webhooks, roots: roots}, nil
}
