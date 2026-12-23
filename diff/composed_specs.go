package diff

import (
	"github.com/getkin/kin-openapi/openapi3"
	"github.com/oasdiff/oasdiff/load"
)

// composedSpecs is the specs of one side of a composed comparison, merged
// into one set of paths and one of webhooks.
type composedSpecs struct {
	paths    *openapi3.Paths
	webhooks map[string]*openapi3.PathItem
}

func newComposedSpecs(specInfos []*load.SpecInfo, includePathParams bool) (*composedSpecs, error) {
	specs := make([]namedSpec, len(specInfos))
	for i, specInfo := range specInfos {
		specs[i] = namedSpec{specInfo.Spec, specInfo.Source.DisplayPath()}
	}
	paths, err := mergedPaths(specs, includePathParams)
	if err != nil {
		return nil, err
	}
	webhooks, err := mergedWebhooks(specs)
	if err != nil {
		return nil, err
	}
	return &composedSpecs{paths: paths, webhooks: webhooks}, nil
}
