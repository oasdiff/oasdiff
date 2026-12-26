package diffwalk

import (
	"github.com/oasdiff/oasdiff/checker/internal/model"
	"github.com/oasdiff/oasdiff/diff"
)

// WalkModifiedResponseHeaders invokes processor for every modified header of
// every modified response of every modified operation.
func WalkModifiedResponseHeaders(diffReport *diff.Comparison, config *model.Config, processor func(h HeaderInfo)) {
	walkModifiedResponses(diffReport, config, func(o OpInfo, responseStatus string, responseDiff *diff.ResponseDiff) {
		if responseDiff.HeadersDiffIgnoringCase == nil {
			return
		}
		for name, headerDiff := range responseDiff.HeadersDiffIgnoringCase.Modified {
			processor(newHeaderInfo(o, responseStatus, responseDiff, name, headerDiff))
		}
	})
}
