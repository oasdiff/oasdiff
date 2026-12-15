package checker

import (
	"github.com/oasdiff/oasdiff/checker/internal/deprecation"
	"github.com/oasdiff/oasdiff/checker/internal/diffwalk"
	"github.com/oasdiff/oasdiff/checker/internal/location"
	"github.com/oasdiff/oasdiff/checker/internal/stability"
	"github.com/oasdiff/oasdiff/diff"
)

const (
	APIPathRemovedWithoutDeprecationId = "api-path-removed-without-deprecation"
	APIPathRemovedWithDeprecationId    = "api-path-removed-with-deprecation"
	APIPathSunsetParseId               = "api-path-sunset-parse"
	APIPathRemovedBeforeSunsetId       = "api-path-removed-before-sunset"
	APIRemovedWithoutDeprecationId     = "api-removed-without-deprecation"
	APIRemovedWithDeprecationId        = "api-removed-with-deprecation"
	APIRemovedBeforeSunsetId           = "api-removed-before-sunset"
)

func APIRemovedCheck(diffReport *diff.Diff, operationsSources diff.OperationsSourcesMap, config *Config) Changes {
	result := make(Changes, 0)
	diffwalk.WalkRemovedOperations(diffReport, operationsSources, config, func(opInfo diffwalk.OpInfo, pathRemoved bool) {
		if pathRemoved {
			stability, err := stability.Level(opInfo.BaseOperation().Extensions)
			if err != nil || stability == StabilityAlpha || stability == StabilityDraft {
				return
			}
		}
		if change := checkAPIRemoval(opInfo, pathRemoved); change != nil {
			result = append(result, change)
		}
	})
	return result
}

func checkAPIRemoval(opInfo diffwalk.OpInfo, isPath bool) Change {
	id, extra, ok := deprecation.Removal(opInfo.BaseOperation().Deprecated, opInfo.BaseOperation().Extensions, deprecation.RemovalIds{
		Removed:         getWithoutDeprecationId(isPath),
		WithDeprecation: getWithDeprecationId(isPath),
		BeforeSunset:    getBeforeSunsetId(isPath),
		SunsetParse:     APIPathSunsetParseId,
	})
	if !ok {
		return nil
	}

	baseSource := location.NewSourceFromOrigin(opInfo.OperationsSources, opInfo.BaseOperation(), opInfo.BaseOperation().Origin)
	return opInfo.NewApiChange(id, extra, "").WithSources(baseSource, location.NewEmptySource())
}

func getWithDeprecationId(isPath bool) string {
	if isPath {
		return APIPathRemovedWithDeprecationId
	}
	return APIRemovedWithDeprecationId
}

func getWithoutDeprecationId(isPath bool) string {
	if isPath {
		return APIPathRemovedWithoutDeprecationId
	}
	return APIRemovedWithoutDeprecationId
}

func getBeforeSunsetId(isPath bool) string {
	if isPath {
		return APIPathRemovedBeforeSunsetId
	}
	return APIRemovedBeforeSunsetId
}
