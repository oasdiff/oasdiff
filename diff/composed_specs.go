package diff

import (
	"maps"

	"github.com/getkin/kin-openapi/openapi3"
	"github.com/oasdiff/oasdiff/load"
)

// composedSpecs is the specs of one side of a composed comparison: their
// paths and their webhooks, each merged into one set, and the spec that each
// operation comes from.
type composedSpecs struct {
	paths    *openapi3.Paths
	webhooks map[string]*openapi3.PathItem
	specOf   specOf
}

func newComposedSpecs(specInfos []*load.SpecInfo, includePathParams bool) (*composedSpecs, error) {
	specs := namedSpecs(specInfos)
	paths, specOf, err := mergedPaths(specs, includePathParams)
	if err != nil {
		return nil, err
	}
	webhooks, webhookSpecOf, err := mergedWebhooks(specs)
	if err != nil {
		return nil, err
	}
	maps.Copy(specOf, webhookSpecOf)
	return &composedSpecs{paths: paths, webhooks: webhooks, specOf: specOf}, nil
}

// composedSpecsOf returns the spec that each operation of a pair is declared
// in, in a composed comparison.
func composedSpecsOf(base, revision *composedSpecs) specsOf {
	return func(operation1, operation2 *openapi3.Operation) (*openapi3.T, *openapi3.T) {
		return base.specOf[operation1], revision.specOf[operation2]
	}
}
