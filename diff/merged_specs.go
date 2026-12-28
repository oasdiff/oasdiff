package diff

import (
	"cmp"
	"maps"

	"github.com/getkin/kin-openapi/openapi3"
)

// mergedSpecs is the specs of one side of a comparison, merged: their paths
// and their webhooks, each as one set, and the spec that each operation is
// declared in. A side is one spec, or several in a composed comparison.
type mergedSpecs struct {
	paths    *openapi3.Paths
	webhooks map[string]*openapi3.PathItem
	specOf   specOf

	declaredNames declaredNames

	// the operations with no security list of their own, to which the root
	// list of their spec applies
	inheritsSecurity map[*openapi3.Operation]bool
}

// declaredNames is the names that operations are declared with: for each
// operation that is merged under a path with other names for its parameters
// than the path it is declared under, the declared name of each path
// parameter that is named differently, by its name in the merged path.
type declaredNames map[*openapi3.Operation]PathParamsMap

// operationPathParamsMap returns the PathParamsMap of a pair of operations:
// that of their merged paths, with each name replaced by the name that the
// operation is declared with.
func operationPathParamsMap(merged PathParamsMap, base, revision PathParamsMap) PathParamsMap {
	if len(base) == 0 && len(revision) == 0 {
		return merged
	}
	if len(merged) == 0 {
		// the merged paths name their parameters alike
		merged = PathParamsMap{}
		for name := range base {
			merged[name] = name
		}
		for name := range revision {
			merged[name] = name
		}
	}
	result := make(PathParamsMap, len(merged))
	for name1, name2 := range merged {
		result[cmp.Or(base[name1], name1)] = cmp.Or(revision[name2], name2)
	}
	return result
}

// specOf is the spec that each operation is declared in. It is keyed by
// operation, since the operations of one merged path item can come from
// different specs.
type specOf map[*openapi3.Operation]*openapi3.T

func newMergedSpecs(specs []namedSpec, includePathParams bool) (*mergedSpecs, error) {
	paths, specOf, renamed, err := mergedPaths(specs, includePathParams)
	if err != nil {
		return nil, err
	}
	webhooks, webhookSpecOf, err := mergedWebhooks(specs)
	if err != nil {
		return nil, err
	}
	maps.Copy(specOf, webhookSpecOf)

	inheritsSecurity := map[*openapi3.Operation]bool{}
	for operation := range specOf {
		if operation.Security == nil {
			inheritsSecurity[operation] = true
		}
	}
	return &mergedSpecs{paths: paths, webhooks: webhooks, specOf: specOf, declaredNames: renamed, inheritsSecurity: inheritsSecurity}, nil
}

// inheritRootSecurity gives each operation that inherits the root security
// list of its spec that list. The merge of several specs has no root list, so
// the operation would otherwise lose the security that it is subject to.
func (specs *mergedSpecs) inheritRootSecurity() {
	for _, pathItem := range specs.paths.Map() {
		specs.inheritRootSecurityIn(pathItem)
	}
	for _, pathItem := range specs.webhooks {
		specs.inheritRootSecurityIn(pathItem)
	}
}

func (specs *mergedSpecs) inheritRootSecurityIn(pathItem *openapi3.PathItem) {
	for method, operation := range pathItem.Operations() {
		spec := specs.specOf[operation]
		if !specs.inheritsSecurity[operation] || spec.Security == nil {
			continue
		}
		inheriting := *operation
		inheriting.Security = &spec.Security
		pathItem.SetOperation(method, &inheriting)
		specs.specOf[&inheriting] = spec
		if names, ok := specs.declaredNames[operation]; ok {
			specs.declaredNames[&inheriting] = names
		}
		specs.inheritsSecurity[&inheriting] = true
	}
}

// carriedParameters returns the parameters of the operation as a request
// carries them: its path parameters under the names of the path that the
// operation is merged under, where they override those of the path item.
func (specs *mergedSpecs) carriedParameters(operation *openapi3.Operation) openapi3.Parameters {
	mergedNames := PathParamsMap{}
	for merged, declared := range specs.declaredNames[operation] {
		mergedNames[declared] = merged
	}
	return renamePathParameters(operation.Parameters, mergedNames)
}

// asSpec returns a copy of spec, the one spec that was merged, with the
// merged paths and webhooks in place of its own.
func (specs *mergedSpecs) asSpec(spec *openapi3.T) *openapi3.T {
	if spec.Paths != nil {
		specs.paths.Extensions = spec.Paths.Extensions
		specs.paths.Origin = spec.Paths.Origin
	}
	result := *spec
	result.Paths = specs.paths
	result.Webhooks = specs.webhooks
	return &result
}
