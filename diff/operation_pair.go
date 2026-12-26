package diff

import (
	"cmp"
	"slices"

	"github.com/getkin/kin-openapi/openapi3"
)

// OperationPair is an operation present in both specs.
type OperationPair struct {
	Path     string // the path, or the name of the webhook
	Method   string
	Webhook  bool
	Base     *openapi3.Operation
	Revision *openapi3.Operation

	// The spec each operation is declared in, for what the operation inherits
	// from the root of its spec. In a composed comparison the operations of
	// one side come from several specs.
	BaseSpec     *openapi3.T
	RevisionSpec *openapi3.T
}

// specsOf returns the spec that each operation of a pair is declared in.
type specsOf func(base, revision *openapi3.Operation) (*openapi3.T, *openapi3.T)

// InheritsSecurity reports whether the operation has no security list of its
// own on either side, so that the root list of its spec applies on both.
func (pair OperationPair) InheritsSecurity() bool {
	return pair.BaseInheritsSecurity() && pair.RevisionInheritsSecurity()
}

// BaseInheritsSecurity reports whether the root list of its spec applies to the base operation.
func (pair OperationPair) BaseInheritsSecurity() bool {
	return inheritsSecurity(pair.Base, pair.BaseSpec)
}

// RevisionInheritsSecurity reports whether the root list of its spec applies to the revision operation.
func (pair OperationPair) RevisionInheritsSecurity() bool {
	return inheritsSecurity(pair.Revision, pair.RevisionSpec)
}

// inheritsSecurity reports whether the operation has no security list of its
// own. In a composed comparison such an operation holds the root list of its
// spec itself; see inheritRootSecurity.
func inheritsSecurity(operation *openapi3.Operation, spec *openapi3.T) bool {
	return operation.Security == nil || operation.Security == &spec.Security
}

// RootSecurityDiff returns the diff of the root security lists of the specs
// that the operation is declared in.
func (pair OperationPair) RootSecurityDiff() *SecurityRequirementsDiff {
	return getSecurityRequirementsDiff(&pair.BaseSpec.Security, &pair.RevisionSpec.Security)
}

// BaseAndRevision returns the operation in the base spec and in the revision spec.
func (pair OperationPair) BaseAndRevision() (base, revision *openapi3.Operation) {
	return pair.Base, pair.Revision
}

// RevisionOperation returns the operation in the revision spec.
func (pair OperationPair) RevisionOperation() *openapi3.Operation {
	return pair.Revision
}

// getAllOperationPairs returns the operations present in both specs: those
// of paths, then those of webhooks.
func getAllOperationPairs(paths, webhooks pathItemPairs, specsOf specsOf) []OperationPair {
	return append(getOperationPairs(paths, false, specsOf), getOperationPairs(webhooks, true, specsOf)...)
}

// getOperationPairs returns the operations of pathItemPairs, which are those
// of paths or of webhooks, sorted by path and method.
func getOperationPairs(pathItemPairs pathItemPairs, webhook bool, specsOf specsOf) []OperationPair {
	result := []OperationPair{}
	for path, pathItemPair := range pathItemPairs {
		for _, method := range methodsToCompare(pathItemPair.PathItem1, pathItemPair.PathItem2) {
			operation1 := pathItemPair.PathItem1.GetOperation(method)
			operation2 := pathItemPair.PathItem2.GetOperation(method)
			if operation1 == nil || operation2 == nil {
				continue
			}
			spec1, spec2 := specsOf(operation1, operation2)
			result = append(result, OperationPair{
				Path:         path,
				Method:       method,
				Webhook:      webhook,
				Base:         operation1,
				Revision:     operation2,
				BaseSpec:     spec1,
				RevisionSpec: spec2,
			})
		}
	}
	slices.SortFunc(result, func(a, b OperationPair) int {
		return cmp.Or(cmp.Compare(a.Path, b.Path), cmp.Compare(a.Method, b.Method))
	})
	return result
}
