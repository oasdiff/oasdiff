package diffwalk

import (
	"github.com/getkin/kin-openapi/openapi3"
	"github.com/oasdiff/oasdiff/checker/internal/adjust"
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
	Path              string // the path, or the name of the webhook
	Webhook           bool   // whether the operation is one of a webhook

	base, revision *openapi3.Operation
}

// BaseOperation returns the operation as the base spec has it, or nil for an
// operation that was added.
func (o OpInfo) BaseOperation() *openapi3.Operation {
	return o.base
}

// RevisionOperation returns the operation as the revision spec has it, or nil
// for an operation that was removed.
func (o OpInfo) RevisionOperation() *openapi3.Operation {
	return o.revision
}

// BaseAndRevision returns both sides of the operation, so that an OpInfo can
// be passed where the place of an element on each side is looked up.
func (o OpInfo) BaseAndRevision() (base, revision *openapi3.Operation) {
	return o.base, o.revision
}

// NewApiChange returns a change in the operation. The change takes its
// operationId and its --attributes values from the revision operation, or
// from the base operation when the operation was removed. The caller adds the
// locations with WithSources.
func (o OpInfo) NewApiChange(id string, args []any, comment string) model.ApiChange {
	operation := o.revision
	if operation == nil {
		operation = o.base
	}
	if o.Webhook {
		return model.NewApiChange(id, o.Config, args, comment, o.OperationsSources, operation, o.Method, model.WebhookPath(o.Path)).
			WithAdjustments(adjust.List{adjust.Webhook{}})
	}
	return model.NewApiChange(id, o.Config, args, comment, o.OperationsSources, operation, o.Method, o.Path)
}

// NewOpInfoFromDiff returns the OpInfo of a modified operation, from its two
// sides: a *diff.MethodDiff, or a diff.OperationPair. path is the path, or
// the name of the webhook when webhook is true.
func NewOpInfoFromDiff(config *model.Config, operations location.Operations, operationsSources diff.OperationsSourcesMap, method, path string, webhook bool) OpInfo {
	base, revision := operations.BaseAndRevision()
	return OpInfo{
		Config:            config,
		OperationsSources: operationsSources,
		Method:            method,
		Path:              path,
		Webhook:           webhook,
		base:              base,
		revision:          revision,
	}
}

// newAddedOpInfo returns the OpInfo of an operation that only the revision
// spec has.
func newAddedOpInfo(config *model.Config, operation *openapi3.Operation, operationsSources diff.OperationsSourcesMap, method, path string, webhook bool) OpInfo {
	return OpInfo{
		Config:            config,
		OperationsSources: operationsSources,
		Method:            method,
		Path:              path,
		Webhook:           webhook,
		revision:          operation,
	}
}

// newRemovedOpInfo returns the OpInfo of an operation that only the base spec
// has.
func newRemovedOpInfo(config *model.Config, operation *openapi3.Operation, operationsSources diff.OperationsSourcesMap, method, path string, webhook bool) OpInfo {
	return OpInfo{
		Config:            config,
		OperationsSources: operationsSources,
		Method:            method,
		Path:              path,
		Webhook:           webhook,
		base:              operation,
	}
}
