package diffwalk

import (
	"github.com/oasdiff/oasdiff/checker/internal/model"
	"github.com/oasdiff/oasdiff/diff"
)

// WalkModifiedOperations invokes processor for every modified operation of
// every modified path. The other walkers over what an operation holds are
// built on it, so that all of them pass over the same missing parts of a diff.
func WalkModifiedOperations(diffReport *diff.Diff, operationsSources diff.OperationsSourcesMap, config *model.Config, processor func(o OpInfo, methodDiff *diff.MethodDiff)) {
	if diffReport == nil || diffReport.PathsDiff == nil {
		return
	}

	for path, pathItem := range diffReport.PathsDiff.Modified {
		if pathItem.OperationsDiff == nil {
			continue
		}
		for method, methodDiff := range pathItem.OperationsDiff.Modified {
			processor(NewOpInfoFromDiff(config, methodDiff, operationsSources, method, path), methodDiff)
		}
	}
}
