package diffwalk

import (
	"github.com/getkin/kin-openapi/openapi3"
	"github.com/oasdiff/oasdiff/checker/internal/location"
	"github.com/oasdiff/oasdiff/checker/internal/model"
	"github.com/oasdiff/oasdiff/diff"
)

// OpInfo bundles the per-operation plumbing that every helper needs
// (Config, Operation, OperationsSources, Method, Path) so signatures
// stay focused on what actually varies. Used as an argument in helper
// functions in order to simplify the function signature.
//
// Operations is set only when the helper is comparing the two sides of
// an operation. Single-side checks like sunset leave it nil and use
// Operation directly.
type OpInfo struct {
	Config            *model.Config
	Operation         *openapi3.Operation
	OperationsSources diff.OperationsSourcesMap
	Method            string
	Path              string
	Operations        location.Operations
}

// NewApiChange builds an model.ApiChange from the operation context carried by o,
// so a caller supplies only what varies per change (id, args, comment) instead
// of repeating config/operationsSources/operation/method/path at every call.
// The caller still chains WithSources / WithDetails as needed.
func (o OpInfo) NewApiChange(id string, args []any, comment string) model.ApiChange {
	return model.NewApiChange(id, o.Config, args, comment, o.OperationsSources, o.Operation, o.Method, o.Path)
}

// BaseOperation returns the base side of the operation. It is for an OpInfo
// built with NewOpInfoFromDiff, which has both sides.
func (o OpInfo) BaseOperation() *openapi3.Operation {
	base, _ := o.Operations.BaseAndRevision()
	return base
}

// OnBase returns the OpInfo with the base side as the operation changes are
// reported on, for a change to something that only the base operation has.
func (o OpInfo) OnBase() OpInfo {
	o.Operation = o.BaseOperation()
	return o
}

func NewOpInfo(config *model.Config, operation *openapi3.Operation, operationsSources diff.OperationsSourcesMap, method, path string) OpInfo {
	return OpInfo{
		Config:            config,
		Operation:         operation,
		OperationsSources: operationsSources,
		Method:            method,
		Path:              path,
	}
}

// NewOpInfoFromDiff is the constructor for a helper that compares the two
// sides of an operation: a *diff.MethodDiff, or a diff.OperationPair. The
// revision side is the operation changes are reported on.
func NewOpInfoFromDiff(config *model.Config, operations location.Operations, operationsSources diff.OperationsSourcesMap, method, path string) OpInfo {
	return OpInfo{
		Config:            config,
		Operation:         operations.RevisionOperation(),
		OperationsSources: operationsSources,
		Method:            method,
		Path:              path,
		Operations:        operations,
	}
}
