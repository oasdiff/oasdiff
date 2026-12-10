package checker

import (
	"github.com/oasdiff/oasdiff/checker/internal/diffwalk"
	"github.com/oasdiff/oasdiff/checker/internal/location"
	"github.com/oasdiff/oasdiff/diff"
)

const (
	RequestBodyRemovedId = "request-body-removed"
)

func RequestBodyRemovedCheck(diffReport *diff.Diff, operationsSources diff.OperationsSourcesMap, config *Config) Changes {
	result := make(Changes, 0)
	if diffReport.PathsDiff == nil {
		return result
	}

	for path, pathItem := range diffReport.PathsDiff.Modified {
		if pathItem.OperationsDiff == nil {
			continue
		}

		for operation, methodDiff := range pathItem.OperationsDiff.Modified {
			if methodDiff.RequestBodyDiff == nil {
				continue
			}

			opInfo := diffwalk.NewOpInfoFromDiff(config, methodDiff, operationsSources, operation, path)

			if methodDiff.RequestBodyDiff.Deleted {
				baseSource := location.RequestBodySource(operationsSources, methodDiff.Base)
				result = append(result, opInfo.NewApiChange(
					RequestBodyRemovedId,
					nil,
					"",
				).WithSources(baseSource, nil))
			}
		}
	}
	return result
}
