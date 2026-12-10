package checker

import (
	"github.com/oasdiff/oasdiff/checker/internal/diffwalk"
	"github.com/oasdiff/oasdiff/checker/internal/location"
	"github.com/oasdiff/oasdiff/diff"
)

const (
	AddedRequiredRequestBodyId = "request-body-added-required"
	AddedOptionalRequestBodyId = "request-body-added-optional"
)

func AddedRequestBodyCheck(diffReport *diff.Diff, operationsSources diff.OperationsSourcesMap, config *Config) Changes {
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
			if methodDiff.RequestBodyDiff.Added {
				id := AddedOptionalRequestBodyId

				if methodDiff.Revision.RequestBody.Value.Required {
					id = AddedRequiredRequestBodyId
				}

				revisionSource := location.RequestBodySource(operationsSources, methodDiff.Revision)
				result = append(result, opInfo.NewApiChange(
					id,
					nil,
					"",
				).WithSources(nil, revisionSource))
			}
		}
	}
	return result
}
