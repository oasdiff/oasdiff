package diffwalk

import (
	"github.com/oasdiff/oasdiff/checker/internal/model"
	"github.com/oasdiff/oasdiff/diff"
)

// WalkModifiedResponseHeaders invokes processor for every modified header of
// every modified response of every modified operation.
func WalkModifiedResponseHeaders(diffReport *diff.Diff, operationsSources diff.OperationsSourcesMap, config *model.Config, processor func(h HeaderInfo)) {
	walkModifiedResponses(diffReport, operationsSources, config, func(o OpInfo, responseStatus string, responseDiff *diff.ResponseDiff) {
		if responseDiff.HeadersDiffIgnoringCase == nil {
			return
		}
		for name, headerDiff := range responseDiff.HeadersDiffIgnoringCase.Modified {
			processor(HeaderInfo{
				OpInfo:         o,
				ResponseStatus: responseStatus,
				ResponseDiff:   responseDiff,
				HeaderName:     name,
				HeaderDiff:     headerDiff,
			})
		}
	})
}
