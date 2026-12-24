package diff

import (
	"github.com/getkin/kin-openapi/openapi3"
	"github.com/oasdiff/oasdiff/load"
)

// composedSpecs is the specs of one side of a composed comparison: their
// paths and their webhooks, each merged into one set, and the spec that each
// operation comes from.
type composedSpecs struct {
	paths    *openapi3.Paths
	webhooks map[string]*openapi3.PathItem

	// specOf is the spec each operation is declared in. It is keyed by
	// operation, since the methods of one merged path can come from
	// different specs.
	specOf map[*openapi3.Operation]*openapi3.T
}

func newComposedSpecs(specInfos []*load.SpecInfo, includePathParams bool) (*composedSpecs, error) {
	specs := namedSpecs(specInfos)
	paths, err := mergedPaths(specs, includePathParams)
	if err != nil {
		return nil, err
	}
	webhooks, err := mergedWebhooks(specs)
	if err != nil {
		return nil, err
	}
	return &composedSpecs{paths: paths, webhooks: webhooks, specOf: getSpecOf(specs)}, nil
}

func getSpecOf(specs []*load.SpecInfo) map[*openapi3.Operation]*openapi3.T {
	result := map[*openapi3.Operation]*openapi3.T{}
	for _, spec := range specs {
		for _, pathItems := range []map[string]*openapi3.PathItem{spec.Spec.Paths.Map(), spec.Spec.Webhooks} {
			for _, pathItem := range pathItems {
				for _, operation := range pathItem.Operations() {
					result[operation] = spec.Spec
				}
			}
		}
	}
	return result
}
