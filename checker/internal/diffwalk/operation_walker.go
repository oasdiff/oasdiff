package diffwalk

import (
	"github.com/oasdiff/oasdiff/checker/internal/model"
	"github.com/oasdiff/oasdiff/diff"
)

// WalkModifiedOperations invokes processor for every modified operation of
// every modified path and webhook. The other walkers over what an operation holds are
// built on it, so that all of them pass over the same missing parts of a diff.
func WalkModifiedOperations(diffReport *diff.Diff, operationsSources diff.OperationsSourcesMap, config *model.Config, processor func(o OpInfo, methodDiff *diff.MethodDiff)) {
	walkModifiedPathItems(diffReport, func(name string, webhook bool, pathDiff *diff.PathDiff) {
		if pathDiff.OperationsDiff == nil {
			return
		}
		for method, methodDiff := range pathDiff.OperationsDiff.Modified {
			o := NewOpInfoFromDiff(config, methodDiff, operationsSources, method, name)
			o.Webhook = webhook
			processor(o, methodDiff)
		}
	})
}
