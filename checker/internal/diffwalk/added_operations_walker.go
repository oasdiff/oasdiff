package diffwalk

import (
	"github.com/oasdiff/oasdiff/checker/internal/model"
	"github.com/oasdiff/oasdiff/diff"
)

// WalkAddedOperations invokes processor for every operation that the base
// does not have: each operation of an added path, and each operation added to
// a path that was there. The OpInfo has a revision operation and no base
// operation.
func WalkAddedOperations(diffReport *diff.Diff, operationsSources diff.OperationsSourcesMap, config *model.Config, processor func(o OpInfo)) {
	if diffReport == nil || diffReport.PathsDiff == nil {
		return
	}
	pathsDiff := diffReport.PathsDiff

	for _, path := range pathsDiff.Added {
		for method, operation := range pathsDiff.Revision.Value(path).Operations() {
			processor(newAddedOpInfo(config, operation, operationsSources, method, path))
		}
	}

	for path, pathDiff := range pathsDiff.Modified {
		if pathDiff.OperationsDiff == nil {
			continue
		}
		for _, method := range pathDiff.OperationsDiff.Added {
			processor(newAddedOpInfo(config, pathDiff.Revision.GetOperation(method), operationsSources, method, path))
		}
	}
}
