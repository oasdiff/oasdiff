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
		}
	}
	return result
}
