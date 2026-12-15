package checker

import (
	"github.com/oasdiff/oasdiff/checker/internal/diffwalk"
	"github.com/oasdiff/oasdiff/checker/internal/location"
	"github.com/oasdiff/oasdiff/diff"
)

const (
	RequiredResponseHeaderRemovedId = "required-response-header-removed"
	OptionalResponseHeaderRemovedId = "optional-response-header-removed"
)

func ResponseHeaderRemovedCheck(diffReport *diff.Diff, operationsSources diff.OperationsSourcesMap, config *Config) Changes {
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

			for _, headerName := range responseDiff.HeadersDiffIgnoringCase.Deleted {
				if responseDiff.Base.Headers[headerName] == nil {
					continue
				}
				header := responseDiff.Base.Headers[headerName].Value
				baseSource := location.NewSourceFromOrigin(operationsSources, methodDiff.Base, header.Origin)
				required := header.Required
				if required {
					result = append(result, opInfo.NewApiChange(
						RequiredResponseHeaderRemovedId,
						[]any{headerName, responseStatus},
						"",
					).WithSources(baseSource, nil))
				} else {
					result = append(result, opInfo.NewApiChange(
						OptionalResponseHeaderRemovedId,
						[]any{headerName, responseStatus},
						"",
					).WithSources(baseSource, nil))
				}
			}
		}
	})
	return result
}
