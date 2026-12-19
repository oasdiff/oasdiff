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

	// Root security and its document origin on each side.
	BaseRootSecurity, RevisionRootSecurity openapi3.SecurityRequirements
	BaseRootOrigin, RevisionRootOrigin     *openapi3.Origin
}

func (pair *OperationPair) setSecurityRoots(base, revision *openapi3.T) {
	pair.BaseRootSecurity, pair.RevisionRootSecurity = base.Security, revision.Security
	pair.BaseRootOrigin, pair.RevisionRootOrigin = base.Origin, revision.Origin
}

// BaseAndRevision returns the operation in the base spec and in the revision spec.
func (pair OperationPair) BaseAndRevision() (base, revision *openapi3.Operation) {
	return pair.Base, pair.Revision
}

// RevisionOperation returns the operation in the revision spec.
func (pair OperationPair) RevisionOperation() *openapi3.Operation {
	return pair.Revision
}

// getOperationPairs returns the operations of pathItemPairs, which are those
// of paths or of webhooks, sorted by path and method.
func getOperationPairs(pathItemPairs pathItemPairs, webhook bool) []OperationPair {
	result := []OperationPair{}
	for path, pathItemPair := range pathItemPairs {
		for _, method := range methodsToCompare(pathItemPair.PathItem1, pathItemPair.PathItem2) {
			operation1 := pathItemPair.PathItem1.GetOperation(method)
			operation2 := pathItemPair.PathItem2.GetOperation(method)
			if operation1 == nil || operation2 == nil {
				continue
			}
			result = append(result, OperationPair{
				Path:     path,
				Method:   method,
				Webhook:  webhook,
				Base:     operation1,
				Revision: operation2,
			})
		}
	}
	slices.SortFunc(result, func(a, b OperationPair) int {
		return cmp.Or(cmp.Compare(a.Path, b.Path), cmp.Compare(a.Method, b.Method))
	})
	return result
}
