package diffwalk

import (
	"github.com/oasdiff/oasdiff/checker/internal/model"
	"github.com/oasdiff/oasdiff/diff"
)

// WalkModifiedResponseHeaders invokes processor for every modified header of
// every modified response of every modified operation.
func WalkModifiedResponseHeaders(diffReport *diff.Diff, operationsSources diff.OperationsSourcesMap, config *model.Config, processor func(h HeaderInfo)) {
	if diffReport.PathsDiff == nil {
		return
	}
	for path, pathItem := range diffReport.PathsDiff.Modified {
		if pathItem.OperationsDiff == nil {
			continue
		}
		for operation, methodDiff := range pathItem.OperationsDiff.Modified {
			if methodDiff.ResponsesDiff == nil || methodDiff.ResponsesDiff.Modified == nil {
				continue
			}
			opInfo := NewOpInfoFromDiff(config, methodDiff, operationsSources, operation, path)
			for responseStatus, responseDiff := range methodDiff.ResponsesDiff.Modified {
				if responseDiff.HeadersDiffIgnoringCase == nil {
					continue
				}
				for name, headerDiff := range responseDiff.HeadersDiffIgnoringCase.Modified {
					processor(HeaderInfo{
						OpInfo:         opInfo,
						ResponseStatus: responseStatus,
						ResponseDiff:   responseDiff,
						HeaderName:     name,
						HeaderDiff:     headerDiff,
					})
				}
			}
		}
	}
}
