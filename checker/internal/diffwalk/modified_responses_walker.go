package diffwalk

import (
	"github.com/oasdiff/oasdiff/checker/internal/model"
	"github.com/oasdiff/oasdiff/diff"
)

// walkModifiedResponses invokes processor for every modified response of
// every modified operation.
func walkModifiedResponses(diffReport *diff.Comparison, config *model.Config, processor func(o OpInfo, responseStatus string, responseDiff *diff.ResponseDiff)) {
	WalkModifiedOperations(diffReport, config, func(o OpInfo, methodDiff *diff.MethodDiff) {
		if methodDiff.ResponsesDiff == nil {
			return
		}
		for responseStatus, responseDiff := range methodDiff.ResponsesDiff.Modified {
			processor(o, responseStatus, responseDiff)
		}
	})
}
