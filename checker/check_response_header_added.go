package checker

import (
	"github.com/oasdiff/oasdiff/checker/internal/diffwalk"
	"github.com/oasdiff/oasdiff/checker/internal/location"
	"github.com/oasdiff/oasdiff/diff"
)

const (
	ResponseHeaderAddedId = "response-header-added"
)

// ResponseHeaderAddedCheck reports a response header that was added. Adding a
// response header is non-breaking, so it is reported at INFO. It is the mirror
// of ResponseHeaderRemovedCheck.
func ResponseHeaderAddedCheck(diffReport *diff.Diff, operationsSources diff.OperationsSourcesMap, config *Config) Changes {
	result := make(Changes, 0)
	diffwalk.WalkModifiedOperations(diffReport, operationsSources, config, func(opInfo diffwalk.OpInfo, methodDiff *diff.MethodDiff) {
		if methodDiff.ResponsesDiff == nil {
			return
		}
		if methodDiff.ResponsesDiff.Modified == nil {
			return
		}
		for responseStatus, responseDiff := range methodDiff.ResponsesDiff.Modified {
			if responseDiff.HeadersDiffIgnoringCase == nil {
				continue
			}

			for _, headerName := range responseDiff.HeadersDiffIgnoringCase.Added {
				if responseDiff.Revision.Headers[headerName] == nil {
					continue
				}
				header := responseDiff.Revision.Headers[headerName].Value
				revisionSource := location.NewSourceFromOrigin(operationsSources, methodDiff.Revision, header.Origin)
				result = append(result, opInfo.NewApiChange(
					ResponseHeaderAddedId,
					[]any{headerName, responseStatus},
					"",
				).WithSources(nil, revisionSource))
			}
		}
	})
	return result
}
