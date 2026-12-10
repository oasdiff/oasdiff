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
// of ResponseHeaderRemovedCheck (see #1033).
func ResponseHeaderAddedCheck(diffReport *diff.Diff, operationsSources diff.OperationsSourcesMap, config *Config) Changes {
	result := make(Changes, 0)
	if diffReport.PathsDiff == nil {
		return result
	}
	for path, pathItem := range diffReport.PathsDiff.Modified {
		if pathItem.OperationsDiff == nil {
			continue
		}
		for operation, methodDiff := range pathItem.OperationsDiff.Modified {
			if methodDiff.ResponsesDiff == nil {
				continue
			}
			if methodDiff.ResponsesDiff.Modified == nil {
				continue
			}
			opInfo := diffwalk.NewOpInfoFromDiff(config, methodDiff, operationsSources, operation, path)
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
		}
	}
	return result
}
