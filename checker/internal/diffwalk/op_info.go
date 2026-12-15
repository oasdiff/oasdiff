package diffwalk

import (
	"github.com/getkin/kin-openapi/openapi3"
	"github.com/oasdiff/oasdiff/checker/internal/location"
	"github.com/oasdiff/oasdiff/checker/internal/model"
	"github.com/oasdiff/oasdiff/diff"
)

// OpInfo is an operation a check looks at, with what it takes to report a
// change in it. A check gets one from a walker.
type OpInfo struct {
	Config            *model.Config
	OperationsSources diff.OperationsSourcesMap
	Method            string
	Path              string

	// Operation is the revision side of a modified operation, and the only
	// side of an added or removed one. A change gets its operationId and its
	// --attributes values from it. A check also reads it for what the
	// operation declares now: its extensions, and the place of an element in
	// the revision.
	Operation *openapi3.Operation

	// Operations holds both sides of a modified operation, and is nil for an
	// added or removed one.
	Operations location.Operations
}

// NewApiChange returns a change in the operation, with the operationId and
// the --attributes values of Operation. The caller adds the locations with
// WithSources.
func (o OpInfo) NewApiChange(id string, args []any, comment string) model.ApiChange {
	return model.NewApiChange(id, o.Config, args, comment, o.OperationsSources, o.Operation, o.Method, o.Path)
}

// NewApiChangeFromBase is NewApiChange with the operationId and the
// --attributes values of the base side of a modified operation. It is for a
// change that removes one of them, which the revision side no longer has.
func (o OpInfo) NewApiChangeFromBase(id string, args []any, comment string) model.ApiChange {
	return model.NewApiChange(id, o.Config, args, comment, o.OperationsSources, o.BaseOperation(), o.Method, o.Path)
}

// BaseOperation returns the base side of a modified operation.
func (o OpInfo) BaseOperation() *openapi3.Operation {
	base, _ := o.Operations.BaseAndRevision()
	return base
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
