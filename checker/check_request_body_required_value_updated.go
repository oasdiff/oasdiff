package checker

import (
	"github.com/oasdiff/oasdiff/checker/internal/diffwalk"
	"github.com/oasdiff/oasdiff/checker/internal/location"
	"github.com/oasdiff/oasdiff/diff"
)

const (
	RequestBodyBecameOptionalId = "request-body-became-optional"
	RequestBodyBecameRequiredId = "request-body-became-required"
)

func RequestBodyRequiredUpdatedCheck(diffReport *diff.Diff, operationsSources diff.OperationsSourcesMap, config *Config) Changes {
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

			if methodDiff.RequestBodyDiff.RequiredDiff == nil {
				continue
			}

			opInfo := diffwalk.NewOpInfoFromDiff(config, methodDiff, operationsSources, operation, path)

			id := RequestBodyBecameOptionalId
			if methodDiff.RequestBodyDiff.RequiredDiff.To == true {
				id = RequestBodyBecameRequiredId
			}

			baseSource, revisionSource := location.RequestBodyFieldSources(operationsSources, methodDiff, "required")
			result = append(result, opInfo.NewApiChange(
				id,
				nil,
				"",
			).WithSources(baseSource, revisionSource))
		}
	}
	return result
}
