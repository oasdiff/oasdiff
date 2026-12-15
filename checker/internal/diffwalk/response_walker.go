package diffwalk

import (
	"github.com/oasdiff/oasdiff/checker/internal/model"
	"github.com/oasdiff/oasdiff/diff"
)

// walkModifiedResponses invokes processor for every modified response of
// every modified operation.
func walkModifiedResponses(diffReport *diff.Diff, operationsSources diff.OperationsSourcesMap, config *model.Config, processor func(o OpInfo, responseStatus string, responseDiff *diff.ResponseDiff)) {
	WalkModifiedOperations(diffReport, operationsSources, config, func(o OpInfo, methodDiff *diff.MethodDiff) {
		if methodDiff.ResponsesDiff == nil {
			return
		}
		for responseStatus, responseDiff := range methodDiff.ResponsesDiff.Modified {
			processor(o, responseStatus, responseDiff)
		}
	})
}
