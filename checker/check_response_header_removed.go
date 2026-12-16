package checker

import (
	"github.com/oasdiff/oasdiff/checker/internal/deprecation"
	"github.com/oasdiff/oasdiff/checker/internal/diffwalk"
	"github.com/oasdiff/oasdiff/checker/internal/location"
	"github.com/oasdiff/oasdiff/diff"
)

const (
	RequiredResponseHeaderRemovedId                = "required-response-header-removed"
	RequiredResponseHeaderRemovedWithDeprecationId = "required-response-header-removed-with-deprecation"
	RequiredResponseHeaderRemovedBeforeSunsetId    = "required-response-header-removed-before-sunset"
	OptionalResponseHeaderRemovedId                = "optional-response-header-removed"
)

// SunsetParse is empty: a header with an invalid sunset date is reported as
// required-response-header-removed, the same as a property.
var requiredResponseHeaderRemovalIds = deprecation.RemovalIds{
	Removed:         RequiredResponseHeaderRemovedId,
	WithDeprecation: RequiredResponseHeaderRemovedWithDeprecationId,
	BeforeSunset:    RequiredResponseHeaderRemovedBeforeSunsetId,
}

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
				if header.Required {
					id, extra, ok := deprecation.Removal(header.Deprecated, header.Extensions, requiredResponseHeaderRemovalIds)
					if !ok {
						continue
					}
					result = append(result, opInfo.NewApiChange(
						id,
						append([]any{headerName, responseStatus}, extra...),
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
