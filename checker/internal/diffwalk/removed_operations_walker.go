package diffwalk

import (
	"github.com/oasdiff/oasdiff/checker/internal/model"
	"github.com/oasdiff/oasdiff/diff"
)

// WalkRemovedOperations invokes processor for every operation that the
// revision no longer has: each operation of a removed path or webhook, and
// each operation removed from a path or a webhook that remains. pathRemoved
// tells the two apart. The OpInfo has a base operation and no revision operation.
func WalkRemovedOperations(diffReport *diff.Diff, operationsSources diff.OperationsSourcesMap, config *model.Config, processor func(o OpInfo, pathRemoved bool)) {
	if diffReport == nil {
		return
	}

	if pathsDiff := diffReport.PathsDiff; pathsDiff != nil {
		for _, path := range pathsDiff.Deleted {
			pathItem := pathsDiff.Base.Value(path)
			if pathItem == nil {
				continue
			}
			for method, operation := range pathItem.Operations() {
				processor(newRemovedOpInfo(config, operation, operationsSources, method, path, false), true)
			}
		}
	}

	if webhooksDiff := diffReport.WebhooksDiff; webhooksDiff != nil {
		for _, name := range webhooksDiff.Deleted {
			pathItem := webhooksDiff.Base[name]
			if pathItem == nil {
				continue
			}
			for method, operation := range pathItem.Operations() {
				processor(newRemovedOpInfo(config, operation, operationsSources, method, name, true), true)
			}
		}
	}

	walkModifiedPathItems(diffReport, func(name string, webhook bool, pathDiff *diff.PathDiff) {
		if pathDiff.OperationsDiff == nil {
			return
		}
		for _, method := range pathDiff.OperationsDiff.Deleted {
			processor(newRemovedOpInfo(config, pathDiff.Base.GetOperation(method), operationsSources, method, name, webhook), false)
		}
	})
}
