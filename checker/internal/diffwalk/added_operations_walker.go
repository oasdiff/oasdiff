package diffwalk

import (
	"github.com/oasdiff/oasdiff/checker/internal/model"
	"github.com/oasdiff/oasdiff/diff"
)

// WalkAddedOperations invokes processor for every operation that the base
// does not have: each operation of an added path, and each operation added to
// a path or a webhook that was there. The OpInfo has a revision operation and no base
// operation.
func WalkAddedOperations(diffReport *diff.Diff, operationsSources diff.OperationsSourcesMap, config *model.Config, processor func(o OpInfo)) {
	if diffReport == nil {
		return
	}

	if pathsDiff := diffReport.PathsDiff; pathsDiff != nil {
		for _, path := range pathsDiff.Added {
			for method, operation := range pathsDiff.Revision.Value(path).Operations() {
				processor(newAddedOpInfo(config, operation, operationsSources, method, path))
			}
		}
	}

	walkModifiedPathItems(diffReport, func(name string, webhook bool, pathDiff *diff.PathDiff) {
		if pathDiff.OperationsDiff == nil {
			return
		}
		for _, method := range pathDiff.OperationsDiff.Added {
			o := newAddedOpInfo(config, pathDiff.Revision.GetOperation(method), operationsSources, method, name)
			o.Webhook = webhook
			processor(o)
		}
	})
}
