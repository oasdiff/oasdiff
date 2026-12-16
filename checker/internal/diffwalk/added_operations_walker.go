package diffwalk

import (
	"github.com/oasdiff/oasdiff/checker/internal/model"
	"github.com/oasdiff/oasdiff/diff"
)

// WalkAddedOperations invokes processor for every operation that the base
// does not have: each operation of an added path or webhook, and each
// operation added to a path or a webhook that was there. pathAdded tells the
// two apart. The OpInfo has a revision operation and no base operation.
func WalkAddedOperations(diffReport *diff.Diff, operationsSources diff.OperationsSourcesMap, config *model.Config, processor func(o OpInfo, pathAdded bool)) {
	if diffReport == nil {
		return
	}

	if pathsDiff := diffReport.PathsDiff; pathsDiff != nil {
		for _, path := range pathsDiff.Added {
			pathItem := pathsDiff.Revision.Value(path)
			if pathItem == nil {
				continue
			}
			for method, operation := range pathItem.Operations() {
				processor(newAddedOpInfo(config, operation, operationsSources, method, path, false), true)
			}
		}
	}

	if webhooksDiff := diffReport.WebhooksDiff; webhooksDiff != nil {
		for _, name := range webhooksDiff.Added {
			pathItem := webhooksDiff.Revision[name]
			if pathItem == nil {
				continue
			}
			for method, operation := range pathItem.Operations() {
				processor(newAddedOpInfo(config, operation, operationsSources, method, name, true), true)
			}
		}
	}

	walkModifiedPathItems(diffReport, func(name string, webhook bool, pathDiff *diff.PathDiff) {
		if pathDiff.OperationsDiff == nil {
			return
		}
		for _, method := range pathDiff.OperationsDiff.Added {
			processor(newAddedOpInfo(config, pathDiff.Revision.GetOperation(method), operationsSources, method, name, webhook), false)
		}
	})
}
