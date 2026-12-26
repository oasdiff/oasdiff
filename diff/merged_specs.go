package diff

import (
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
}

// specOf is the spec that each operation is declared in. It is keyed by
// operation, since the operations of one merged path item can come from
// different specs.
type specOf map[*openapi3.Operation]*openapi3.T

func newMergedSpecs(specs []namedSpec, includePathParams bool) (*mergedSpecs, error) {
	paths, specOf, err := mergedPaths(specs, includePathParams)
	if err != nil {
		return nil, err
	}
	webhooks, webhookSpecOf, err := mergedWebhooks(specs)
	if err != nil {
		return nil, err
	}
	maps.Copy(specOf, webhookSpecOf)
	return &mergedSpecs{paths: paths, webhooks: webhooks, specOf: specOf}, nil
}

// inheritRootSecurity gives each operation that has no security list of its
// own the root list of the spec that it is declared in. The merge of several
// specs has no root list, so the operation would otherwise lose the security
// that it is subject to.
//
// The operation is replaced by a copy whose list points at the root list of
// its spec, which is how OperationPair tells an inherited list from the
// operation's own.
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
		if operation.Security != nil || spec.Security == nil {
			continue
		}
		inheriting := *operation
		inheriting.Security = &spec.Security
		pathItem.SetOperation(method, &inheriting)
		specs.specOf[&inheriting] = spec
	}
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

// mergedSpecsOf returns the spec that each operation of a pair is declared in.
func mergedSpecsOf(base, revision *mergedSpecs) specsOf {
	return func(operation1, operation2 *openapi3.Operation) (*openapi3.T, *openapi3.T) {
		return base.specOf[operation1], revision.specOf[operation2]
	}
}
