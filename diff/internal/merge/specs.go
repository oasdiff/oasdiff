package merge

import (
	"maps"

	"github.com/getkin/kin-openapi/openapi3"
)

// Specs is the specs of one side of a comparison, merged: their paths
// and their webhooks, each as one set, and what the merge records about each
// of their operations. A side is one spec, or several in a composed comparison.
type Specs struct {
	Paths      *openapi3.Paths
	Webhooks   map[string]*openapi3.PathItem
	Operations Operations
}

// Operations is what the merge records about each operation. It is
// keyed by operation, since the operations of one merged path item can come
// from different specs and from different paths.
type Operations map[*openapi3.Operation]Operation

// Operation is what the merge records about one operation.
type Operation struct {
	Spec *openapi3.T // the spec that the operation is declared in

	// whether the operation has no security list of its own, so that the root
	// list of its spec applies to it
	InheritsSecurity bool

	// The name that the operation declares for each path parameter of its
	// merged path, by the name in the merged path. It holds every path
	// parameter, also one that the two paths name alike, so that a map of
	// names built from it is complete. It is empty for an operation that is
	// declared under its merged path.
	//
	// For example, POST is declared under /pet/{petId} and merged under
	// /pet/{id}. Its DeclaredNames is {"id": "petId"}.
	//
	// The merge leaves the parameters of an operation under their declared
	// names, so this is what tells that petId of POST is id of the path.
	DeclaredNames map[string]string

	// The path level parameters that the operation holds itself: those of
	// the path item it is declared in that its merged path item does not
	// hold. They are among the parameters of the operation.
	//
	// In the example above, petId of POST is one: /pet/{petId} declares it,
	// and the merged path item holds id.
	FromPathLevel openapi3.Parameters
}

// New merges the specs of one side of a comparison. With includePathParams,
// paths that differ in the names of their parameters are different paths.
func New(specs []NamedSpec, includePathParams bool) (*Specs, error) {
	paths, operations, err := mergedPaths(specs, includePathParams)
	if err != nil {
		return nil, err
	}
	webhooks, webhookOperations, err := mergedWebhooks(specs)
	if err != nil {
		return nil, err
	}
	maps.Copy(operations, webhookOperations)
	return &Specs{Paths: paths, Webhooks: webhooks, Operations: operations}, nil
}

// InheritRootSecurity gives each operation that inherits the root security
// list of its spec that list. The merge of several specs has no root list, so
// the operation would otherwise lose the security that it is subject to.
func (specs *Specs) InheritRootSecurity() {
	for _, pathItem := range specs.Paths.Map() {
		specs.inheritRootSecurityIn(pathItem)
	}
	for _, pathItem := range specs.Webhooks {
		specs.inheritRootSecurityIn(pathItem)
	}
}

func (specs *Specs) inheritRootSecurityIn(pathItem *openapi3.PathItem) {
	for method, operation := range pathItem.Operations() {
		merged := specs.Operations[operation]
		if !merged.InheritsSecurity || merged.Spec.Security == nil {
			continue
		}
		inheriting := *operation
		inheriting.Security = &merged.Spec.Security
		pathItem.SetOperation(method, &inheriting)
		specs.Operations[&inheriting] = merged
	}
}

// CarriedParameters returns the parameters of the operation as a request
// carries them: its path parameters under the names of the path that the
// operation is merged under, where they override the path level parameters.
func (specs *Specs) CarriedParameters(operation *openapi3.Operation) openapi3.Parameters {
	mergedNames := map[string]string{}
	for merged, declared := range specs.Operations[operation].DeclaredNames {
		mergedNames[declared] = merged
	}
	return withPathParameterNames(operation.Parameters, mergedNames)
}

// AsSpec returns a copy of spec, the one spec that was merged, with the
// merged paths and webhooks in place of its own.
func (specs *Specs) AsSpec(spec *openapi3.T) *openapi3.T {
	if spec.Paths != nil {
		specs.Paths.Extensions = spec.Paths.Extensions
		specs.Paths.Origin = spec.Paths.Origin
	}
	result := *spec
	result.Paths = specs.Paths
	result.Webhooks = specs.Webhooks
	return &result
}
