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
	diffwalk.WalkModifiedOperations(diffReport, operationsSources, config, func(opInfo diffwalk.OpInfo, methodDiff *diff.MethodDiff) {
		if methodDiff.RequestBodyDiff == nil {
			return
		}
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
	})
	return result
}
