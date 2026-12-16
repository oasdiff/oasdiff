package diffwalk

import (
	"github.com/getkin/kin-openapi/openapi3"
	"github.com/oasdiff/oasdiff/checker/internal/model"
	"github.com/oasdiff/oasdiff/diff"
)

// WalkRemovedOperations invokes processor for every operation that the
// revision no longer has. withPathItem says whether the operation was removed
// with its path item, a path or a webhook, or from a path item that remains.
// The OpInfo has a base operation and no revision operation.
func WalkRemovedOperations(diffReport *diff.Diff, operationsSources diff.OperationsSourcesMap, config *model.Config, processor func(o OpInfo, withPathItem bool)) {
	walkRemovedPathItems(diffReport, func(name string, webhook bool, pathItem *openapi3.PathItem) {
		for method, operation := range pathItem.Operations() {
			processor(newRemovedOpInfo(config, operation, operationsSources, method, name, webhook), true)
		}
	})

	walkModifiedPathItems(diffReport, func(name string, webhook bool, pathDiff *diff.PathDiff) {
		if pathDiff.OperationsDiff == nil {
			return
		}
		for _, method := range pathDiff.OperationsDiff.Deleted {
			processor(newRemovedOpInfo(config, pathDiff.Base.GetOperation(method), operationsSources, method, name, webhook), false)
		}
	})
}
