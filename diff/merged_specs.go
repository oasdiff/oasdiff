package diff

import (
	"maps"

	"github.com/getkin/kin-openapi/openapi3"
)

// mergedSpecs is the specs of one side of a comparison, merged: their paths
// and their webhooks, each as one set, and what the merge records about each
// of their operations. A side is one spec, or several in a composed comparison.
type mergedSpecs struct {
	paths      *openapi3.Paths
	webhooks   map[string]*openapi3.PathItem
	operations mergedOperations
}

// mergedOperations is what the merge records about each operation. It is
// keyed by operation, since the operations of one merged path item can come
// from different specs and from different paths.
type mergedOperations map[*openapi3.Operation]mergedOperation

// mergedOperation is what the merge records about one operation.
type mergedOperation struct {
	spec *openapi3.T // the spec that the operation is declared in

	// whether the operation has no security list of its own, so that the root
	// list of its spec applies to it
	inheritsSecurity bool

	// The name that the operation declares for each path parameter that its
	// merged path names differently, by the name in the merged path. It is
	// empty for an operation that is declared under the names of its merged
	// path.
	//
	// For example, POST is declared under /pet/{petId} and merged under
	// /pet/{id}. Its declaredNames is {"id": "petId"}.
	//
	// The merge leaves the parameters of an operation under their declared
	// names, so this is what tells that petId of POST is id of the path.
	declaredNames PathParamsMap
}

func newMergedSpecs(specs []namedSpec, includePathParams bool) (*mergedSpecs, error) {
	paths, operations, err := mergedPaths(specs, includePathParams)
	if err != nil {
		return nil, err
	}
	webhooks, webhookOperations, err := mergedWebhooks(specs)
	if err != nil {
		return nil, err
	}
	maps.Copy(operations, webhookOperations)
	return &mergedSpecs{paths: paths, webhooks: webhooks, operations: operations}, nil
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
		merged := specs.operations[operation]
		if !merged.inheritsSecurity || merged.spec.Security == nil {
			continue
		}
		inheriting := *operation
		inheriting.Security = &merged.spec.Security
		pathItem.SetOperation(method, &inheriting)
		specs.operations[&inheriting] = merged
	}
}

// carriedParameters returns the parameters of the operation as a request
// carries them: its path parameters under the names of the path that the
// operation is merged under, where they override those of the path item.
func (specs *mergedSpecs) carriedParameters(operation *openapi3.Operation) openapi3.Parameters {
	mergedNames := PathParamsMap{}
	for merged, declared := range specs.operations[operation].declaredNames {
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
