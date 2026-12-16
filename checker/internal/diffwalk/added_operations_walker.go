package diffwalk

import (
	"github.com/getkin/kin-openapi/openapi3"
	"github.com/oasdiff/oasdiff/checker/internal/model"
	"github.com/oasdiff/oasdiff/diff"
)

// WalkAddedOperations invokes processor for every operation that the base
// does not have. withPathItem says whether the operation was added with its
// path item, a path or a webhook, or to a path item that was there. The
// OpInfo has a revision operation and no base operation.
func WalkAddedOperations(diffReport *diff.Diff, operationsSources diff.OperationsSourcesMap, config *model.Config, processor func(o OpInfo, withPathItem bool)) {
	walkAddedPathItems(diffReport, func(name string, webhook bool, pathItem *openapi3.PathItem) {
		for method, operation := range pathItem.Operations() {
			processor(newAddedOpInfo(config, operation, operationsSources, method, name, webhook), true)
		}
	})

	walkModifiedPathItems(diffReport, func(name string, webhook bool, pathDiff *diff.PathDiff) {
		if pathDiff.OperationsDiff == nil {
			return
		}
		for _, method := range pathDiff.OperationsDiff.Added {
			processor(newAddedOpInfo(config, pathDiff.Revision.GetOperation(method), operationsSources, method, name, webhook), false)
		}
	})
}
